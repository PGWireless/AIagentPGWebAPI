package qiniu

import (
	"encoding/json"
	"errors"
	"fmt"
)

type CallbackStatusCode int

const (
	Success CallbackStatusCode = iota
	Waiting
	Dealing
	Failure
	CommitFailed
)

type SourceInfo struct {
	ID          string `json:"id"`
	Pipeline    string `json:"pipeline"`
	Code        int    `json:"code"`
	Desc        string `json:"desc"`
	Reqid       string `json:"reqid"`
	InputBucket string `json:"inputBucket"`
	InputKey    string `json:"inputKey"`
}

func (si *SourceInfo) parseCallbackStatusCode() error {
	switch CallbackStatusCode(si.Code) {
	case Waiting:
		return errors.New("等待处理：" + si.Desc)
	case Dealing:
		return errors.New("正在处理" + si.Desc)
	case Failure:
		return errors.New("处理失败" + si.Desc)
	case CommitFailed:
		return errors.New("提交失败" + si.Desc)
	}

	return nil
}

type CallbackAuditResult struct {
	*SourceInfo `json:",inline"`
	AuditResult *AuditResult
}

type VideoCallBackResult struct {
	*SourceInfo `json:",inline"`
	Items       []struct {
		Cmd    string `json:"cmd"`
		Code   int    `json:"code"`
		Desc   string `json:"desc"`
		Result struct {
			Disable bool `json:"disable"`
			Result  struct {
				Scenes struct {
					Politician struct {
						Segments []struct {
							Cuts []struct {
								Offset int `json:"offset"`
								Result struct {
									Faces []struct {
										BoundingBox struct {
											Pts   [][]int `json:"pts"`
											Score float32 `json:"score"`
										} `json:"bounding_box"`
									} `json:"faces"`
									Label string `json:"label"`
								} `json:"result"`
								Suggestion string `json:"suggestion"`
								URI        string `json:"uri"`
							} `json:"cuts"`
							OffsetBegin int    `json:"offset_begin"`
							OffsetEnd   int    `json:"offset_end"`
							Suggestion  string `json:"suggestion"`
						} `json:"segments"`
						Suggestion string `json:"suggestion"`
					} `json:"politician"`
					Pulp struct {
						Segments []struct {
							Cuts []struct {
								Offset int `json:"offset"`
								Result struct {
									Label string  `json:"label"`
									Score float32 `json:"score"`
								} `json:"result"`
								Suggestion string `json:"suggestion"`
								URI        string `json:"uri"`
							} `json:"cuts"`
							OffsetBegin int    `json:"offset_begin"`
							OffsetEnd   int    `json:"offset_end"`
							Suggestion  string `json:"suggestion"`
						} `json:"segments"`
						Suggestion string `json:"suggestion"`
					} `json:"pulp"`
					Terror struct {
						Segments []struct {
							Cuts []struct {
								Offset int `json:"offset"`
								Result struct {
									Label string  `json:"label"`
									Score float32 `json:"score"`
								} `json:"result"`
								Suggestion string `json:"suggestion"`
								URI        string `json:"uri"`
							} `json:"cuts"`
							OffsetBegin int    `json:"offset_begin"`
							OffsetEnd   int    `json:"offset_end"`
							Suggestion  string `json:"suggestion"`
						} `json:"segments"`
						Suggestion string `json:"suggestion"`
					} `json:"terror"`
				} `json:"scenes"`
				Suggestion string `json:"suggestion"`
			} `json:"result"`
		} `json:"result"`
		ReturnOld int `json:"returnOld"`
	} `json:"items"`
}

func (vcbr *VideoCallBackResult) pulpAudit(cfg *AuditConfig, auditResult *AuditResult) {
	for _, v := range vcbr.Items {
		for _, vv := range v.Result.Result.Scenes.Pulp.Segments {
			for _, vvv := range vv.Cuts {
				pulpScore := vvv.Result.Score
				switch Label(vvv.Result.Label) {
				case Pulp:
					if pulpScore > cfg.Porn.Max {
						auditResult.Detail[string(Porn)] = fmt.Sprintf(abnormalAuditDescription, Porn, pulpScore, "max", cfg.Porn.Max, FailPass)
						auditResult.Status = FailPass
						return
					} else if pulpScore > cfg.Porn.Min {
						auditResult.Detail[string(Porn)] = fmt.Sprintf(abnormalAuditDescription, Porn, pulpScore, "min", cfg.Porn.Max, Suspect)
						auditResult.Status = Suspect
					}
				case Sexy:
					if pulpScore > cfg.Porn.Max {
						auditResult.Detail[string(Porn)] = fmt.Sprintf(abnormalAuditDescription, Sexy, pulpScore, "max", cfg.Porn.Max, Suspect)
						auditResult.Status = Suspect
					}
				}
			}
		}
	}
}

func (vcbr *VideoCallBackResult) politicianAudit(cfg *AuditConfig, auditResult *AuditResult) {
	for _, v := range vcbr.Items {
		for _, vv := range v.Result.Result.Scenes.Politician.Segments {
			for _, vvv := range vv.Cuts {
				for _, vvvv := range vvv.Result.Faces {
					politicianScore := vvvv.BoundingBox.Score
					if politicianScore > cfg.Politic.Max {
						auditResult.Detail[string(Politics)] = fmt.Sprintf(abnormalAuditDescription, Politics, politicianScore, "max", cfg.Politic.Max, FailPass)
						auditResult.Status = FailPass
						break
					} else if politicianScore > cfg.Politic.Min {
						auditResult.Detail[string(Politics)] = fmt.Sprintf(abnormalAuditDescription, Politics, politicianScore, "min", cfg.Politic.Max, Suspect)
						auditResult.Status = Suspect
					}
				}
			}
		}
	}
}

func (vcbr *VideoCallBackResult) terrorAudit(cfg *AuditConfig, auditResult *AuditResult) {
	for _, v := range vcbr.Items {
		for _, vv := range v.Result.Result.Scenes.Terror.Segments {
			for _, vvv := range vv.Cuts {
				terrorScore := vvv.Result.Score
				switch Label(vvv.Result.Label) {
				case Normal:
				default:
					if terrorScore > cfg.Terrorism.Max {
						auditResult.Detail[string(Terrorism)] = fmt.Sprintf(abnormalAuditDescription, Terrorism, terrorScore, "max", cfg.Terrorism.Max, FailPass)
						auditResult.Status = FailPass
						return
					} else if terrorScore > cfg.Terrorism.Min {
						auditResult.Detail[string(Terrorism)] = fmt.Sprintf(abnormalAuditDescription, Terrorism, terrorScore, "min", cfg.Terrorism.Max, Suspect)
						auditResult.Status = Suspect
					}
				}

			}
		}
	}
}

type ImageCallBackResult struct {
	*SourceInfo `json:",inline"`
	Items       []struct {
		Cmd    string `json:"cmd"`
		Code   int    `json:"code"`
		Desc   string `json:"desc"`
		Result struct {
			Disable bool `json:"disable"`
			Result  struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Scenes  struct {
					Politician struct {
						Result struct {
							Faces []struct {
								BoundingBox struct {
									Pts   [][]int `json:"pts"`
									Score float32 `json:"score"`
								} `json:"bounding_box"`
							} `json:"faces"`
							Label string `json:"label"`
						} `json:"result"`
						Suggestion string `json:"suggestion"`
					} `json:"politician"`
					Pulp struct {
						Result struct {
							Label string  `json:"label"`
							Score float32 `json:"score"`
						} `json:"result"`
						Suggestion string `json:"suggestion"`
					} `json:"pulp"`
					Terror struct {
						Result struct {
							Label string  `json:"label"`
							Score float32 `json:"score"`
						} `json:"result"`
						Suggestion string `json:"suggestion"`
					} `json:"terror"`
				} `json:"scenes"`
				Suggestion string `json:"suggestion"`
			} `json:"result"`
		} `json:"result"`
		ReturnOld int `json:"returnOld"`
	} `json:"items"`
}

func (icbr *ImageCallBackResult) pulpAudit(cfg *AuditConfig, auditResult *AuditResult) {
	for _, v := range icbr.Items {
		pulpScore := v.Result.Result.Scenes.Pulp.Result.Score
		switch Label(v.Result.Result.Scenes.Pulp.Result.Label) {
		case Sexy:
			if pulpScore > cfg.Porn.Max {
				auditResult.Detail[string(Porn)] = fmt.Sprintf(abnormalAuditDescription, Sexy, pulpScore, "max", cfg.Porn.Max, Suspect)
				auditResult.Status = Suspect
			}
		case Pulp:
			if pulpScore > cfg.Porn.Max {
				auditResult.Detail[string(Porn)] = fmt.Sprintf(abnormalAuditDescription, Porn, pulpScore, "max", cfg.Porn.Max, FailPass)
				auditResult.Status = FailPass
				return
			} else if pulpScore > cfg.Porn.Min {
				auditResult.Detail[string(Porn)] = fmt.Sprintf(abnormalAuditDescription, Porn, pulpScore, "min", cfg.Porn.Max, Suspect)
				auditResult.Status = Suspect
			}
		}
	}
}

func (icbr *ImageCallBackResult) politicianAudit(cfg *AuditConfig, auditResult *AuditResult) {
	for _, v := range icbr.Items {
		for _, vv := range v.Result.Result.Scenes.Politician.Result.Faces {
			politicianScore := vv.BoundingBox.Score
			if politicianScore > cfg.Politic.Max {
				auditResult.Detail[string(Politics)] = fmt.Sprintf(abnormalAuditDescription, Politics, politicianScore, "max", cfg.Politic.Max, FailPass)
				auditResult.Status = FailPass
				break
			} else if politicianScore > cfg.Politic.Min {
				auditResult.Detail[string(Politics)] = fmt.Sprintf(abnormalAuditDescription, Politics, politicianScore, "min", cfg.Politic.Max, Suspect)
				auditResult.Status = Suspect
			}
		}
	}
}

func (icbr *ImageCallBackResult) terrorAudit(cfg *AuditConfig, auditResult *AuditResult) {
	for _, v := range icbr.Items {
		terrorScore := v.Result.Result.Scenes.Terror.Result.Score
		switch Label(v.Result.Result.Scenes.Terror.Result.Label) {
		case Normal:
		default:
			if terrorScore > cfg.Terrorism.Max {
				auditResult.Detail[string(Terrorism)] = fmt.Sprintf(abnormalAuditDescription, Terrorism, terrorScore, "max", cfg.Terrorism.Max, FailPass)
				auditResult.Status = FailPass
				return
			} else if terrorScore > cfg.Terrorism.Min {
				auditResult.Detail[string(Terrorism)] = fmt.Sprintf(abnormalAuditDescription, Terrorism, terrorScore, "min", cfg.Terrorism.Max, Suspect)
				auditResult.Status = Suspect
			}
		}
	}
}

func (qn *QiNiu) ImageAuditCallback(b []byte) (*CallbackAuditResult, error) {
	callBackResult := new(ImageCallBackResult)
	err := json.Unmarshal(b, callBackResult)
	if err != nil {
		return nil, err
	}

	err = callBackResult.parseCallbackStatusCode()
	if err != nil {
		return nil, err
	}

	callbackAuditResult := &CallbackAuditResult{
		SourceInfo: callBackResult.SourceInfo,
		AuditResult: &AuditResult{
			Status: Pass,
			Detail: map[string]string{},
		},
	}

	scenes := []Scene{Terrorism, Politics, Porn}
	for _, v := range scenes {
		switch v {
		case Terrorism:
			callBackResult.terrorAudit(qn.auditCfg, callbackAuditResult.AuditResult)
		case Politics:
			callBackResult.politicianAudit(qn.auditCfg, callbackAuditResult.AuditResult)
		case Porn:
			callBackResult.pulpAudit(qn.auditCfg, callbackAuditResult.AuditResult)
		default:
			return nil, errors.New("unknow scenes")
		}

		if callbackAuditResult.AuditResult.Status == FailPass {
			return callbackAuditResult, nil
		}
	}

	return callbackAuditResult, nil
}

func (qn *QiNiu) VideoAuditCallback(b []byte) (*CallbackAuditResult, error) {
	callBackResult := new(VideoCallBackResult)
	err := json.Unmarshal(b, callBackResult)
	if err != nil {
		return nil, err
	}

	err = callBackResult.parseCallbackStatusCode()
	if err != nil {
		return nil, err
	}

	callbackAuditResult := &CallbackAuditResult{
		SourceInfo: callBackResult.SourceInfo,
		AuditResult: &AuditResult{
			Status: Pass,
			Detail: map[string]string{},
		},
	}

	scenes := []Scene{Terrorism, Politics, Porn}
	for _, v := range scenes {
		switch v {
		case Terrorism:
			callBackResult.terrorAudit(qn.auditCfg, callbackAuditResult.AuditResult)
		case Politics:
			callBackResult.politicianAudit(qn.auditCfg, callbackAuditResult.AuditResult)
		case Porn:
			callBackResult.pulpAudit(qn.auditCfg, callbackAuditResult.AuditResult)
		default:
			return nil, errors.New("unknow scenes")
		}

		if callbackAuditResult.AuditResult.Status == FailPass {
			return callbackAuditResult, nil
		}
	}

	return callbackAuditResult, nil
}
