package qiniu

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/qiniu/go-sdk/v7/auth/qbox"
)

// AsyncPackage 异步打包
func (s *QiNiu) AsyncPackage(ctx context.Context, pkgName string, urls []string) (string, error) {
	// 将文件key进行上传
	var b bytes.Buffer
	for _, url := range urls {
		line := base64.URLEncoding.EncodeToString([]byte(url))
		b.WriteString("/url/" + line + "\n")
	}

	hashData := md5.Sum(b.Bytes())
	urlKey := hex.EncodeToString(hashData[:])
	_, err := s.UploadWithContext(ctx, urlKey, b.Bytes())
	if err != nil {
		return "", err
	}

	saveAs := fmt.Sprintf("%s:%s", s.cfg.Bucket, pkgName)
	pkgURL := fmt.Sprintf("%s?bucket=%s&key=%s&fops=mkzip/4/|saveas/%s",
		"https://api.qiniu.com/pfop/",
		s.cfg.Bucket,
		urlKey,
		base64.URLEncoding.EncodeToString([]byte(saveAs)),
	)

	// 构造打包请求
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, pkgURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	token, err := s.AccessToken(req)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "QBox "+token)

	// 发送打包请求
	ret, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	defer ret.Body.Close()
	body, _ := io.ReadAll(ret.Body)

	var task struct {
		PersistentID string `json:"persistentId"`
	}
	err = json.Unmarshal(body, &task)
	if err != nil {
		fmt.Println("get qiniu job id failed: ", err.Error())
	}

	return task.PersistentID, nil
}

type PackageStatus string

const (
	PackageDone       PackageStatus = "done"
	PackagePending    PackageStatus = "pending"
	PackageProcessing PackageStatus = "processing"
	PackageFailed     PackageStatus = "failed"
)

func (s *QiNiu) fromQiNiuPackageStatus(i int) PackageStatus {
	status := PackageFailed
	switch i {
	case 0:
		status = PackageDone
	case 1:
		status = PackagePending
	case 2:
		status = PackageProcessing
	case 3:
		status = PackageFailed
	}
	return status
}

// GetAsyncPackageStatus 获取异步打包结果
func (s *QiNiu) GetAsyncPackageStatus(ctx context.Context, pkgID string) (PackageStatus, string, error) {
	u := fmt.Sprintf("http://api.qiniu.com/status/get/prefop?id=%s", pkgID)
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return PackageFailed, "", err
	}
	rsp, err := http.DefaultClient.Do(r)
	if err != nil {
		return PackageFailed, "", err
	}
	if rsp.StatusCode != rsp.StatusCode {
		if rsp.StatusCode > 500 {
			return PackageFailed, "", ierr.NewError(rsp.StatusCode, "query package status response not ok", "query package status response not ok")
		}
		return PackageFailed, "", ierr.NewWarn(rsp.StatusCode, "query package status response not ok", "query package status response not ok")
	}
	defer rsp.Body.Close()
	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		return PackageFailed, "", err
	}
	var taskStatus struct {
		Code  int    `json:"code"`
		Error string `json:"error"`
		Items []struct {
			Code  int    `json:"code"`
			Error string `json:"error"`
			Key   string `json:"key"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &taskStatus); err != nil {
		return PackageFailed, "", err
	}
	status := s.fromQiNiuPackageStatus(taskStatus.Code)
	if status == PackageFailed {
		return PackageFailed, "", ierr.NewWarn(http.StatusBadRequest,
			fmt.Sprintf("qiniu response code=%d error=%s", taskStatus.Code, taskStatus.Error),
			fmt.Sprintf("qiniu response code=%d error=%s", taskStatus.Code, taskStatus.Error))
	}

	return status, taskStatus.Items[len(taskStatus.Items)-1].Key, nil
}

// AccessToken 访问token
func (s *QiNiu) AccessToken(req *http.Request) (string, error) {
	mac := qbox.NewMac(s.cfg.AccessKey, s.cfg.SecretKey)
	return mac.SignRequest(req)
}
