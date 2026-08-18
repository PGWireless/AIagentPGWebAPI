package qiniu

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/qiniu/go-sdk/v7/auth"
	"github.com/qiniu/go-sdk/v7/client"
)

type Scene string

const (
	Terrorism Scene = "terrorism"
	Politics  Scene = "politics"
	Porn      Scene = "porn"
)

type QiniuAuditSuggestion string

const (
	Block QiniuAuditSuggestion = "block"
)

type Label string

const (
	Normal Label = "normal"
	Sexy   Label = "sexy"
	Pulp   Label = "pulp"
)

type Status string

const (
	Pass     Status = "pass"
	Suspect  Status = "suspect"
	FailPass Status = "failPass"
)

type (
	AuditResult struct {
		Status Status
		Detail map[string]string
	}
	AuditConfig struct {
		Porn      *Range
		Politic   *Range
		Terrorism *Range
		Antispam  *Range
		Ads       *Range
		Behavior  *Range
	}
	Range struct {
		Max float32
		Min float32
	}
)

const (
	TextAuditUrl     = "http://ai.qiniuapi.com/v3/text/censor"
	ImageAuditUrl    = "http://ai.qiniuapi.com/v3/image/censor"
	VideoAuditUrl    = "http://ai.qiniuapi.com/v3/video/censor"
	VideoJobQueryUrl = "http://ai.qiniuapi.com/v3/jobs/video/%s"
)

var (
	abnormalAuditDescription = "%s audit score: %f higher than %s thereshold %f, suggestion %s\n"
	normalAuditDescription   = "%s audit score %f, suggestion %s"
)

func (qn *QiNiu) getRequest(
	method, path, content, rawquery,
	contentType string,
	scenes ...string,
) (*http.Request, error) {
	type Req struct {
		Data *struct {
			Uri  string `json:"uri"`
			Text string `json:"text"`
		} `json:"data"`
		Params *struct {
			Scenes []string `json:"scenes"`
		} `json:"params"`
	}

	var (
		err     error
		b       []byte
		httpReq *http.Request
	)

	req := &Req{
		Data: &struct {
			Uri  string "json:\"uri\""
			Text string "json:\"text\""
		}{
			Uri:  content,
			Text: content,
		},
		Params: &struct {
			Scenes []string "json:\"scenes\""
		}{
			Scenes: scenes,
		},
	}

	b, err = json.Marshal(req)
	if err != nil {
		return nil, err
	}

	if method == "GET" {
		httpReq, err = http.NewRequest(method, path, nil)
	} else {
		httpReq, err = http.NewRequest(method, path, strings.NewReader(string(b)))
	}
	if err != nil {
		return nil, err
	}

	httpReq.Header.Add("Content-Type", "application/json")
	if contentType != "" {
		httpReq.Header.Add("Content-Type", contentType)
	}
	httpReq.URL.RawQuery = rawquery

	err = auth.New(qn.cfg.AccessKey, qn.cfg.SecretKey).AddToken(auth.TokenQiniu, httpReq)
	if err != nil {
		return nil, err
	}

	return httpReq, nil
}

func (ma *QiNiu) doWithContext(ctx context.Context, req *http.Request, response *http.Response, ret interface{}) error {
	logger := log.WithContext(ctx, ma.logger)
	var err error
	if req != nil {
		response, err = client.DefaultClient.Do(context.Background(), req)
		if err != nil {
			return err
		}
	}

	defer response.Body.Close()
	rspBody, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	if response.StatusCode != 200 {
		logger.Log(log.LevelWarn,
			"message", fmt.Sprintf("responseStatusCode=%d reponseHeaderXReqid=%s responseBody=%s", response.StatusCode, response.Header.Get("X-Reqid"), string(rspBody)),
			"timeAt", time.Now().Format(time.RFC3339),
		)

		return errors.New(response.Status)
	}

	return json.Unmarshal(rspBody, ret)
}

func (ma *QiNiu) do(req *http.Request, response *http.Response, ret interface{}) error {
	return ma.doWithContext(context.Background(), req, response, ret)
}

func (qn *QiNiu) TextAudit(content string) (*AuditResult, error) {
	type Res struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Result  *struct {
			Scenes *struct {
				Antispam *struct {
					Details []*struct {
						Score float32 `json:"score"`
						Label string  `json:"label"`
					} `json:"details"`
					Suggestion string `json:"suggestion"`
				} `json:"antispam"`
			} `json:"scenes"`
		} `json:"result"`
	}
	arsp := new(Res)
	req, err := qn.getRequest("POST", TextAuditUrl, content, "", "", "antispam")
	if err != nil {
		return nil, err
	}
	err = qn.do(req, nil, arsp)
	if err != nil {
		return nil, err
	}

	ares := &AuditResult{
		Status: Pass,
	}

	detail := make(map[string]string)
	for _, v := range arsp.Result.Scenes.Antispam.Details {
		switch v.Label {
		case string(Porn):
			if v.Score >= qn.auditCfg.Porn.Max {
				detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, Porn, v.Score, "max", qn.auditCfg.Porn.Max)
				ares.Status = FailPass
			} else if v.Score < qn.auditCfg.Porn.Max && v.Score >= qn.auditCfg.Porn.Min {
				ares.Status = Suspect
				detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, Porn, v.Score, "min", qn.auditCfg.Porn.Min)
			}
		case string(Politics):
			if v.Score >= qn.auditCfg.Politic.Max {
				detail[string(Politics)] += fmt.Sprintf(abnormalAuditDescription, Politics, v.Score, "max", qn.auditCfg.Politic.Max)
				ares.Status = FailPass
			} else if v.Score < qn.auditCfg.Politic.Max && v.Score >= qn.auditCfg.Politic.Min {
				ares.Status = Suspect
				detail[string(Politics)] += fmt.Sprintf(abnormalAuditDescription, Politics, v.Score, "min", qn.auditCfg.Politic.Min)
			}
		case string(Terrorism):
			if v.Score >= qn.auditCfg.Terrorism.Max {
				detail[string(Terrorism)] = fmt.Sprintf(abnormalAuditDescription, Terrorism, v.Score, "max", qn.auditCfg.Terrorism.Max)
				ares.Status = FailPass
			} else if v.Score < qn.auditCfg.Terrorism.Max && v.Score >= qn.auditCfg.Terrorism.Min {
				ares.Status = Suspect
				detail[string(Terrorism)] += fmt.Sprintf(abnormalAuditDescription, Terrorism, v.Score, "min", qn.auditCfg.Terrorism.Min)
			}
		default:
			detail[v.Label] = fmt.Sprintf("%s: score %f", v.Label, v.Score)
		}
	}

	ares.Detail = detail

	return ares, nil
}

func (qn *QiNiu) ImageAudit(url string) (*AuditResult, error) {
	type (
		Details struct {
			Details []*struct {
				Score      float32 `json:"score"`
				Suggestion string  `json:"suggestion"`
				Label      string  `json:"label"`
			}
			Suggestion string `json:"suggestion"`
		}
		Res struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Result  *struct {
				Scenes *struct {
					Terror     *Details `json:"terror"`
					Politician *Details `json:"politician"`
					Pulp       *Details `json:"pulp"`
				} `json:"scenes"`
				Suggestion string `json:"suggestion"`
			} `json:"result"`
		}
	)

	arsp := new(Res)
	// 图片检测类型定义
	scenes := []string{"pulp", "terror", "politician"}
	req, err := qn.getRequest("POST", ImageAuditUrl,
		url, "", "", scenes...)
	if err != nil {
		return nil, err
	}

	err = qn.do(req, nil, arsp)
	if err != nil {
		return nil, err
	}

	detail := make(map[string]string)
	ares := &AuditResult{
		Status: Pass,
		Detail: detail,
	}

	for _, v := range arsp.Result.Scenes.Pulp.Details {
		switch Label(v.Label) {
		case Normal:
			detail[string(Porn)] += fmt.Sprintf(normalAuditDescription, v.Label, v.Score, v.Suggestion)
		case Sexy:
			if v.Score >= qn.auditCfg.Porn.Max {
				detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, v.Label, v.Score, "max", qn.auditCfg.Porn.Max, v.Suggestion)
				ares.Status = Suspect
			} else if v.Score < qn.auditCfg.Porn.Max && v.Score >= qn.auditCfg.Porn.Min {
				detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, v.Label, v.Score, "min", qn.auditCfg.Porn.Min, v.Suggestion)
			}
		case Pulp:
			if v.Score >= qn.auditCfg.Porn.Max {
				detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, v.Label, v.Score, "max", qn.auditCfg.Porn.Max, v.Suggestion)
				ares.Status = FailPass
				return ares, nil
			} else if v.Score < qn.auditCfg.Porn.Max && v.Score >= qn.auditCfg.Porn.Min {
				ares.Status = Suspect
				detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, v.Label, v.Score, "min", qn.auditCfg.Porn.Min, v.Suggestion)
			}
		default:
			return nil, errors.New("unknown label")
		}

	}

	for _, v := range arsp.Result.Scenes.Politician.Details {
		switch Label(v.Label) {
		case Normal:
			detail[string(Politics)] += fmt.Sprintf(normalAuditDescription, v.Label, v.Score, v.Suggestion)
		default:
			if v.Score >= qn.auditCfg.Politic.Max {
				detail[string(Politics)] += fmt.Sprintf(abnormalAuditDescription, v.Label, v.Score, "max", qn.auditCfg.Politic.Max, v.Suggestion)
				ares.Status = FailPass
				return ares, nil
			} else if v.Score < qn.auditCfg.Politic.Max && v.Score >= qn.auditCfg.Politic.Min && ares.Status != FailPass {
				ares.Status = Suspect
				detail[string(Politics)] += fmt.Sprintf(abnormalAuditDescription, v.Label, v.Score, "min", qn.auditCfg.Politic.Min, v.Suggestion)
			}
		}
	}

	for _, v := range arsp.Result.Scenes.Terror.Details {
		switch Label(v.Label) {
		case Normal:
			detail[string(Terrorism)] += fmt.Sprintf(normalAuditDescription, v.Label, v.Score, v.Suggestion)
		default:
			if v.Score >= qn.auditCfg.Terrorism.Max {
				detail[string(Terrorism)] += fmt.Sprintf(abnormalAuditDescription, v.Label, v.Score, "max", qn.auditCfg.Terrorism.Max, v.Suggestion)
				ares.Status = FailPass
				return ares, nil
			} else if v.Score < qn.auditCfg.Terrorism.Max && v.Score >= qn.auditCfg.Terrorism.Min {
				ares.Status = Suspect
				detail[string(Terrorism)] += fmt.Sprintf(abnormalAuditDescription, v.Label, v.Score, "min", qn.auditCfg.Terrorism.Min, v.Suggestion)
			}
		}

	}

	ares.Detail = detail

	return ares, nil
}

func (qn *QiNiu) VideoAudit(url string) (*AuditResult, error) {
	type (
		Details []*struct {
			Score      float32 `json:"score"`
			Suggestion string  `json:"suggestion"`
			Label      string  `json:"label"`
		}
		Labels struct {
			Cuts []*struct {
				Details    Details `json:"details"`
				Suggestion string  `json:"suggestion"`
				Offset     int     `json:"offset"`
			} `json:"cuts"`
			Suggestion string `json:"suggestion"`
		}
		jobRes struct {
			JobID string `json:"job"`
		}
		Res struct {
			Status string `json:"status"`
			Result *struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Result  *struct {
					Scenes *struct {
						Terror     *Labels `json:"terror"`
						Politician *Labels `json:"politician"`
						Pulp       *Labels `json:"pulp"`
					} `json:"scenes"`
					Suggestion string `json:"suggestion"`
				} `json:"result"`
			} `json:"result"`
			Error string `json:"error"`
		}
	)

	jobrsp := new(jobRes)
	auditRsp := new(Res)
	//视频抽帧检测类型定义
	scenes := []string{"pulp", "terror", "politician"}
	req, err := qn.getRequest("POST", VideoAuditUrl,
		url, "", "", scenes...)
	if err != nil {
		return nil, err
	}

	err = qn.do(req, nil, jobrsp)
	if err != nil {
		return nil, err
	}

	req, err = qn.getRequest("GET", fmt.Sprintf(VideoJobQueryUrl, jobrsp.JobID),
		"", "", "")
	if err != nil {
		return nil, err
	}

	for {
		err = qn.do(req, nil, auditRsp)
		if err != nil {
			return nil, err
		}
		if auditRsp.Status == "FINISHED" {
			break
		}
		if auditRsp.Status == "FAILED" {
			return nil, errors.New(auditRsp.Error)
		}

		time.Sleep(time.Second * 2)
	}

	detail := make(map[string]string)
	ares := &AuditResult{
		Status: Pass,
		Detail: detail,
	}

	for _, v := range auditRsp.Result.Result.Scenes.Pulp.Cuts {
		for _, vv := range v.Details {
			switch Label(vv.Label) {
			case Normal:
				detail[string(Porn)] += fmt.Sprintf(normalAuditDescription, vv.Label, vv.Score, vv.Suggestion)
			case Sexy:
				if vv.Score >= qn.auditCfg.Porn.Max {
					detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, vv.Label, vv.Score, "max", qn.auditCfg.Porn.Max, v.Suggestion)
					ares.Status = Suspect
				} else if vv.Score < qn.auditCfg.Porn.Max && vv.Score >= qn.auditCfg.Porn.Min {
					detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, vv.Label, vv.Score, "min", qn.auditCfg.Porn.Min, v.Suggestion)
				}
			case Pulp:
				if vv.Score >= qn.auditCfg.Porn.Max {
					detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, vv.Label, vv.Score, "max", qn.auditCfg.Porn.Max, v.Suggestion)
					ares.Status = FailPass
					return ares, nil
				} else if vv.Score < qn.auditCfg.Porn.Max && vv.Score >= qn.auditCfg.Porn.Min {
					ares.Status = Suspect
					detail[string(Porn)] += fmt.Sprintf(abnormalAuditDescription, vv.Label, vv.Score, "min", qn.auditCfg.Porn.Min, v.Suggestion)
				}
			default:
				return nil, errors.New("unknown label")
			}
		}
	}

	for _, v := range auditRsp.Result.Result.Scenes.Politician.Cuts {
		for _, vv := range v.Details {
			switch Label(vv.Label) {
			case Normal:
				detail[string(Politics)] += fmt.Sprintf(normalAuditDescription, vv.Label, vv.Score, v.Suggestion)
			default:
				if vv.Score >= qn.auditCfg.Politic.Max {
					detail[string(Politics)] += fmt.Sprintf(abnormalAuditDescription, vv.Label, vv.Score, "max", qn.auditCfg.Politic.Max, v.Suggestion)
					ares.Status = FailPass
					return ares, nil
				} else if vv.Score < qn.auditCfg.Politic.Max && vv.Score >= qn.auditCfg.Politic.Min {
					ares.Status = Suspect
					detail[string(Politics)] += fmt.Sprintf(abnormalAuditDescription, vv.Label, vv.Score, "min", qn.auditCfg.Politic.Min, v.Suggestion)
				}
			}
		}
	}

	for _, v := range auditRsp.Result.Result.Scenes.Terror.Cuts {
		for _, vv := range v.Details {
			switch Label(vv.Label) {
			case Normal:
				detail[string(Terrorism)] += fmt.Sprintf(normalAuditDescription, vv.Label, vv.Score, v.Suggestion)
			default:
				if vv.Score >= qn.auditCfg.Terrorism.Max {
					detail[string(Terrorism)] += fmt.Sprintf(abnormalAuditDescription, vv.Label, vv.Score, "max", qn.auditCfg.Terrorism.Max, v.Suggestion)
					ares.Status = FailPass
					return ares, nil
				} else if vv.Score < qn.auditCfg.Terrorism.Max && vv.Score >= qn.auditCfg.Terrorism.Min {
					ares.Status = Suspect
					detail[string(Terrorism)] += fmt.Sprintf(abnormalAuditDescription, vv.Label, vv.Score, "min", qn.auditCfg.Terrorism.Min, v.Suggestion)
				}
			}
		}
	}

	ares.Detail = detail

	return ares, nil
}
