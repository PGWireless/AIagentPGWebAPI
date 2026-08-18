package qiniu

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"math"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"

	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/qiniu/go-sdk/v7/auth"
	"github.com/qiniu/go-sdk/v7/client"
	"github.com/qiniu/go-sdk/v7/storage"
)

const Schema = "qiniu"

type PfopProcessStatus int

const (
	ProcessingWithSuccess PfopProcessStatus = iota
	Awaiting
	Processing
	Failed
	SuccessButNotifyFailed
)

type Config struct {
	AccessKey string
	SecretKey string
	Bucket    string
	Url       string
	IsPrivate bool
	Region    string
}

func (s *Config) GetRegion() *storage.Region {
	switch strings.ToLower(s.Region) {
	case "huadong":
		return &storage.ZoneHuadong
	case "huabei":
		return &storage.ZoneHuabei
	case "huanan":
		return &storage.ZoneHuanan
	case "beimei":
		return &storage.ZoneBeimei
	case "xinjiapo":
		return &storage.ZoneXinjiapo
	}
	return &storage.ZoneHuadong
}

func NewQiNiuWithoutAudit(cfg *Config, logger log.Logger) *QiNiu {
	return NewQiNiu(cfg, &AuditConfig{}, logger)
}

func NewQiNiu(cfg *Config, auditCfg *AuditConfig, logger log.Logger) *QiNiu {
	if auditCfg == nil {
		return NewQiNiuWithoutAudit(cfg, logger)
	}
	if auditCfg.Politic == nil {
		auditCfg.Politic = &Range{
			Max: 1,
			Min: 1,
		}
	}
	if auditCfg.Porn == nil {
		auditCfg.Porn = &Range{
			Max: 1,
			Min: 1,
		}
	}
	if auditCfg.Terrorism == nil {
		auditCfg.Terrorism = &Range{
			Max: 1,
			Min: 1,
		}
	}
	if logger == nil {
		logger = log.DefaultLogger
	}

	qiniu := &QiNiu{
		cfg:      cfg,
		auditCfg: auditCfg,
		logger:   logger,
	}
	return qiniu
}

type QiNiu struct {
	cfg      *Config
	auditCfg *AuditConfig
	logger   log.Logger
}

type UploadResult struct {
	URI       string `json:"uri"`
	Key       string `json:"key"`
	Url       string `json:"url"`
	Size      int64  `json:"size"`
	Width     int64  `json:"width"`
	Height    int64  `json:"height"`
	HashKey   string `json:"hashKey"`
	IsPrivate bool   `json:"isPrivate"`
	MimeType  string `json:"mimeType"`
	Ext       string `json:"ext"`
}

func (s *UploadResult) IsVideo() bool {
	return strings.Index(s.MimeType, "video") != -1
}

func (s *QiNiu) Screenshot(key string, offset, width, height int64) (*UploadResult, error) {
	fops := fmt.Sprintf("vframe/jpg/offset/%v", offset)
	if width != 0 {
		fops = fmt.Sprintf("%s/w/%v", fops, width)
	}
	if height != 0 {
		fops = fmt.Sprintf("%s/h/%v", fops, height)
	}
	url := fmt.Sprintf("%s/%s", s.cfg.Url, key)
	rsp, err := http.Get(url + "?" + fops)
	if err != nil {
		return nil, fmt.Errorf("7牛视频截图请求发送失败,error=%s", err.Error())
	}
	defer rsp.Body.Close()
	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		return nil, fmt.Errorf("7牛视频截图读取数据失败,error=%s", err.Error())
	}
	screenKey := fmt.Sprintf("%s-%v.jpg", key, offset)
	ret, err := s.Upload(screenKey, body)
	if err != nil {
		return nil, err
	}
	if ret.Width == 0 {
		ret.Width = width
	}
	if ret.Height == 0 {
		ret.Height = height
	}
	return ret, nil
}

func (s *QiNiu) GetSizeOfURL(url string) int64 {
	rsp, err := http.Head(url)
	if err != nil {
		return 0
	}
	return rsp.ContentLength
}

func (s *QiNiu) ParsePath(p string, isPrivate bool, expire time.Duration) string {
	u := s.cfg.Url + p
	if isPrivate {
		// 七牛底层默认会加"/"
		p = strings.TrimLeft(p, "/")
		mac := auth.New(s.cfg.AccessKey, s.cfg.SecretKey)
		deadline := time.Now().Add(time.Second * expire).Unix()
		u = storage.MakePrivateURL(mac, s.cfg.Url, p, deadline)
	}

	return u
}

func (s *QiNiu) Delete(key string) error {
	if strings.HasPrefix(key, "/") {
		key = strings.TrimLeft(key, "/")
	}
	mac := auth.New(s.cfg.AccessKey, s.cfg.SecretKey)
	cfg := &storage.Config{
		Region: s.cfg.GetRegion(),
	}
	mgr := storage.NewBucketManager(mac, cfg)
	return mgr.Delete(s.cfg.Bucket, key)
}

// 执行拷贝逻辑
func (s *QiNiu) Copy(srcBucket, srcKey string, destBucket, destKey string, force bool) error {
	if strings.HasPrefix(srcKey, "/") {
		srcKey = strings.TrimLeft(srcKey, "/")
	}
	if strings.HasPrefix(destKey, "/") {
		destKey = strings.TrimLeft(destKey, "/")
	}
	mac := auth.New(s.cfg.AccessKey, s.cfg.SecretKey)
	cfg := &storage.Config{
		Region: s.cfg.GetRegion(),
	}
	mgr := storage.NewBucketManager(mac, cfg)
	err := mgr.Copy(srcBucket, srcKey, destBucket, destKey, force)
	qiniuerr, ok := err.(*client.ErrorInfo)
	if ok && !force && qiniuerr.Code == 614 {
		// 文件已存在且非强制拷贝 就默认表示已完成
		return nil
	}

	return err
}

// FileInfo 文件基本信息
type FileInfo struct {

	// 资源内容的大小，单位：字节。
	Fsize int64 `json:"fsize"`

	// 文件的HASH值，使用hash值算法计算。
	Hash string `json:"hash"`

	// 资源的 MIME 类型。
	MimeType string `json:"mimeType"`

	/**
	 * 资源的存储类型
	 * 0 表示标准存储
	 * 1 表示低频存储
	 * 2 表示归档存储
	 * 3 表示深度归档存储
	 */
	Type int `json:"type"`

	// 上传时间，单位：100纳秒，其值去掉低七位即为Unix时间戳。
	PutTime int64 `json:"putTime"`

	/**
	 * 归档/深度归档存储文件的解冻状态，归档/深度归档文件冻结时，不返回该字段。
	 * 1 表示解冻中
	 * 2 表示解冻完成
	 */
	RestoreStatus int `json:"restoreStatus"`

	/**
	 * 文件的存储状态，即禁用状态和启用状态间的的互相转换，请参考：文件状态。
	 * 0 表示启用
	 * 1 表示禁用
	 */
	Status int `json:"status"`

	/**
	 * 文件的 md5 值
	 */
	Md5 string `json:"md5"`

	/**
	 * 文件上传时设置的endUser
	 */
	EndUser string `json:"endUser"`

	/**
	 * 文件过期删除日期，int64 类型，Unix 时间戳格式，具体文件过期日期计算参考 生命周期管理。
	 * 文件在设置过期时间后才会返回该字段（通过生命周期规则设置文件过期时间，仅对该功能发布后满足规则条件新上传文件返回该字段；
	 * 历史文件想要返回该字段需要在功能发布后可通过 修改文件过期删除时间 API 或者 修改文件生命周期 API 指定过期时间；对于已
	 * 经设置过过期时间的历史文件，到期都会正常过期删除，只是服务端没有该字段返回)
	 *
	 * 例如：值为1568736000的时间，表示文件会在2019/9/18当天内删除。
	 */
	Expiration int64 `json:"expiration"`

	/**
	 * 文件生命周期中转为低频存储的日期，int64 类型，Unix 时间戳格式 ，具体日期计算参考 生命周期管理。
	 * 文件在设置转低频后才会返回该字段（通过生命周期规则设置文件转低频，仅对该功能发布后满足规则条件新上传文件返回该字段；
	 * 历史文件想要返回该字段需要在功能发布后可通过 修改文件生命周期 API 指定转低频时间；对于已经设置过转低频时间的历史文
	 * 件，到期都会正常执行，只是服务端没有该字段返回)
	 *
	 * 例如：值为1568736000的时间，表示文件会在2019/9/18当天转为低频存储类型。
	 */
	TransitionToIA int64 `json:"transitionToIA"`

	/**
	 * 文件生命周期中转为归档存储的日期，int64 类型，Unix 时间戳格式 ，具体日期计算参考 生命周期管理。
	 * 文件在设置转归档后才会返回该字段（通过生命周期规则设置文件转归档，仅对该功能发布后满足规则条件新上传文件返回该字段；
	 * 历史文件想要返回该字段需要在功能发布后可通过 修改文件生命周期 API 指定转归档时间；对于已经设置过转归档时间的历史文
	 * 件，到期都会正常执行，只是服务端没有该字段返回)
	 *
	 * 例如：值为1568736000的时间，表示文件会在2019/9/18当天转为归档存储类型。
	 */
	TransitionToArchive int64 `json:"transitionToARCHIVE"`

	/**
	 * 文件生命周期中转为深度归档存储的日期，int64 类型，Unix 时间戳格式 ，具体日期计算参考 生命周期管理。
	 * 文件在设置转深度归档后才会返回该字段（通过生命周期规则设置文件转深度归档，仅对该功能发布后满足规则条件新上传文件返回该字段；
	 * 历史文件想要返回该字段需要在功能发布后可通过 修改文件生命周期 API 指定转深度归档时间；对于已经设置过转深度归档时间的历史文
	 * 件，到期都会正常执行，只是服务端没有该字段返回)
	 *
	 * 例如：值为1568736000的时间，表示文件会在2019/9/18当天转为深度归档存储类型。
	 */
	TransitionToDeepArchive int64 `json:"transitionToDeepArchive"`

	// 分拣分片信息，可能为空
	Parts []int64 `json:"parts"`
}

func (s *QiNiu) fromQiNiuFileInfo(f *storage.FileInfo) *FileInfo {
	return &FileInfo{
		Fsize:                   f.Fsize,
		Hash:                    f.Hash,
		MimeType:                f.MimeType,
		Type:                    f.Type,
		PutTime:                 f.PutTime,
		RestoreStatus:           f.RestoreStatus,
		Status:                  f.Status,
		Md5:                     f.Md5,
		EndUser:                 f.EndUser,
		Expiration:              f.Expiration,
		TransitionToIA:          f.TransitionToIA,
		TransitionToArchive:     f.TransitionToArchive,
		TransitionToDeepArchive: f.TransitionToDeepArchive,
		Parts:                   f.Parts,
	}
}

// FileStat 获取文件信息
func (s *QiNiu) GetFileInfo(key string) (*FileInfo, error) {
	if strings.HasPrefix(key, "/") {
		key = strings.TrimLeft(key, "/")
	}
	mac := auth.New(s.cfg.AccessKey, s.cfg.SecretKey)
	cfg := &storage.Config{
		Region: s.cfg.GetRegion(),
	}
	mgr := storage.NewBucketManager(mac, cfg)
	fileInfo, err := mgr.Stat(s.cfg.Bucket, key)
	if err != nil {
		return nil, err
	}
	return s.fromQiNiuFileInfo(&fileInfo), nil
}

type ImageInfo struct {
	Size        int64  `json:"size"`
	Format      string `json:"format"`
	Width       int64  `json:"width"`
	Height      int64  `json:"height"`
	ColorModel  string `json:"colorModel"`
	Orientation string `json:"orientation"`
}

func (s *QiNiu) UrlJoinPath(base, path string) string {
	return strings.TrimSuffix(base, "/") + "/" + strings.TrimPrefix(path, "/")
}

// GetImageInfo 获取图片信息
func (s *QiNiu) GetImageInfo(key string) (*ImageInfo, error) {
	if strings.HasPrefix(key, "/") {
		key = strings.TrimLeft(key, "/")
	}
	keyurl := s.UrlJoinPath(s.cfg.Url, key)
	keyurl = keyurl + "?imageInfo"
	resp, err := http.Get(keyurl)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	rb, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	res := &ImageInfo{}
	if err := json.Unmarshal(rb, res); err != nil {
		return nil, err
	}
	return res, nil
}

// GetVideoInfo 获取视频信息
func (s *QiNiu) GetVideoInfo(key string) (*VideoInfo, error) {
	if strings.HasPrefix(key, "/") {
		key = strings.TrimLeft(key, "/")
	}
	keyurl := s.UrlJoinPath(s.cfg.Url, key)
	return s.getVideoInfo(keyurl)
}

func (s *QiNiu) GenerateUploadToken(key, mineType string) string {
	sourceInfo := "imageInfo"
	if strings.HasPrefix(mineType, "video") {
		sourceInfo = "avinfo.video"
	}

	putPolicy := storage.PutPolicy{
		Scope:        fmt.Sprintf("%v:%v", s.cfg.Bucket, key),
		SaveKey:      key,
		ForceSaveKey: true,
		Expires:      7200,
		ReturnBody:   fmt.Sprintf(`{"mimeType":$(mimeType),"width":$(%s.width),"height":$(%s.height),"key":"$(key)","hash":"$(etag)","size":$(fsize),"bucket":"$(bucket)","name":"$(x:name)"}`, sourceInfo, sourceInfo),
	}

	return putPolicy.UploadToken(auth.New(s.cfg.AccessKey, s.cfg.SecretKey))
}

type GenerateUploadTokenRequest struct {
	Key           *string        // 限定图片key
	KeyPrefix     *string        // 限定图片key前缀
	Expire        *time.Duration // 限定token过期时间（不指定则为3600s）
	ReturnBody    *string        // 自定义返回上传端的结构
	FileSizeLimit *int64         // 限定是上传文件最大值(单位：byte)
	MimeLimit     *string        // 限定上传文件类型
}

func (r *GenerateUploadTokenRequest) SetKey(v string) *GenerateUploadTokenRequest {
	r.Key = &v
	return r
}
func (r *GenerateUploadTokenRequest) SetKeyPrefix(v string) *GenerateUploadTokenRequest {
	r.KeyPrefix = &v
	return r
}
func (r *GenerateUploadTokenRequest) SetExpire(v time.Duration) *GenerateUploadTokenRequest {
	r.Expire = &v
	return r
}
func (r *GenerateUploadTokenRequest) SetReturnBody(v string) *GenerateUploadTokenRequest {
	r.ReturnBody = &v
	return r
}
func (r *GenerateUploadTokenRequest) SetFileSizeLimit(v int64) *GenerateUploadTokenRequest {
	r.FileSizeLimit = &v
	return r
}
func (r *GenerateUploadTokenRequest) SetMimeLimit(v string) *GenerateUploadTokenRequest {
	r.MimeLimit = &v
	return r
}

func (s *QiNiu) GenerateUploadTokenWithParam(r *GenerateUploadTokenRequest) string {
	putPolicy := storage.PutPolicy{}
	putPolicy.Scope = s.cfg.Bucket
	if r.Key != nil && *r.Key != "" {
		putPolicy.Scope = fmt.Sprintf("%s:%s", s.cfg.Bucket, *r.Key)
		putPolicy.InsertOnly = 1
	}
	if r.KeyPrefix != nil && *r.KeyPrefix != "" {
		putPolicy.Scope = fmt.Sprintf("%s:%s", s.cfg.Bucket, *r.KeyPrefix)
		putPolicy.IsPrefixalScope = 1
	}
	putPolicy.Expires = 3600
	if r.Expire != nil && *r.Expire != 0 {
		putPolicy.Expires = uint64(r.Expire.Seconds())
	}
	putPolicy.ReturnBody = `{"mimeType":$(mimeType),"key":"$(key)","hash":"$(etag)","size":$(fsize),"bucket":"$(bucket)","name":"$(x:name)"}`
	if r.ReturnBody != nil && *r.ReturnBody != "" {
		putPolicy.ReturnBody = *r.ReturnBody
	}
	if r.FileSizeLimit != nil && *r.FileSizeLimit != 0 {
		putPolicy.FsizeLimit = *r.FileSizeLimit
	}
	if r.MimeLimit != nil && *r.MimeLimit != "" {
		putPolicy.MimeLimit = *r.MimeLimit
	}

	return putPolicy.UploadToken(auth.New(s.cfg.AccessKey, s.cfg.SecretKey))
}

func (s *QiNiu) UploadWithContext(ctx context.Context, key string, body []byte) (*UploadResult, error) {
	if strings.HasPrefix(key, "/") {
		key = strings.TrimLeft(key, "/")
	}
	upToken := s.GenerateUploadToken(key, "")

	cfg := &storage.Config{}
	cfg.Zone = s.cfg.GetRegion()
	cfg.UseHTTPS = false
	cfg.UseCdnDomains = true

	formUploader := storage.NewFormUploader(cfg)
	var ret struct {
		Hash     string `json:"hash"`
		Key      string `json:"key"`
		Width    int64  `json:"width"`
		Height   int64  `json:"height"`
		Size     int64  `json:"size"`
		MimeType string `json:"mimeType"`
	}
	putExtra := storage.PutExtra{
		Params: map[string]string{},
	}
	err := formUploader.Put(ctx, &ret, upToken, key, bytes.NewReader(body), int64(len(body)), &putExtra)
	if err != nil {
		cfgString, _ := json.Marshal(s.cfg)

		msg := fmt.Sprintf("upload error: %s, token=%s, region=%s, cfg=%s, key=%s",
			err.Error(),
			upToken,
			s.cfg.GetRegion(),
			cfgString,
			key,
		)

		if strings.Contains(err.Error(), storage.ErrMaxUpRetry) {
			return nil, ierr.InvalidArgument(msg, msg)
		}

		return nil, errors.New(msg)
	}

	rs := &UploadResult{
		Key:       ret.Key,
		Url:       fmt.Sprintf("%s/%s", s.cfg.Url, ret.Key),
		URI:       fmt.Sprintf("%s://%s/%s", Schema, s.cfg.Bucket, ret.Key),
		IsPrivate: s.cfg.IsPrivate,
		HashKey:   ret.Hash,
		Width:     ret.Width,
		Height:    ret.Height,
		Size:      ret.Size,
		MimeType:  ret.MimeType,
		Ext:       path.Ext(key),
	}
	if rs.IsVideo() {
		videoInfo, err := s.getVideoInfo(rs.Url)
		if err == nil {
			rs.Width = videoInfo.GetWidth()
			rs.Height = videoInfo.GetHeight()
		}
	}

	return rs, nil
}

func (s *QiNiu) Upload(key string, body []byte) (*UploadResult, error) {
	return s.UploadWithContext(context.Background(), key, body)
}

func (s *QiNiu) VideoTranscoding(ctx context.Context, key, format string) (string, error) {
	elements := strings.Split(key, ".")
	if len(elements) > 2 {
		msg := fmt.Sprintf("无效文件key: %s", key)
		return "", ierr.InvalidArgument(msg, msg)
	}

	newKey := fmt.Sprintf("%s-%d", key, time.Now().Unix())
	if len(elements) == 2 {
		newKey = fmt.Sprintf("%s-%d.%s", elements[0], time.Now().Unix(), elements[1])
	}

	saveAs := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", s.cfg.Bucket, newKey)))
	url := fmt.Sprintf(
		"https://api.qiniu.com/pfop?bucket=%s&key=%s&fops=avthumb/%s/vcodec/libx264/avsmart/1|saveas/%s",
		s.cfg.Bucket,
		key, format,
		saveAs,
	)

	return s.doVideoTranscoding(ctx, url, newKey)
}

func (s *QiNiu) doVideoTranscoding(ctx context.Context, url, newKey string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	accessToken, err := s.AccessToken(req)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "QBox "+accessToken)

	ret, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	defer ret.Body.Close()
	body, err := io.ReadAll(ret.Body)
	if err != nil {
		return "", err
	}

	var job struct {
		PersistentID string `json:"persistentId"`
		Error        string `json:"error"`
		Desc         string `json:"desc"`
	}
	err = json.Unmarshal(body, &job)
	if err != nil {
		msg := fmt.Sprintf("get qiniu job id failed: %s", err.Error())
		return "", ierr.InvalidArgument(msg, msg)
	}

	if job.Error != "" {
		return "", ierr.InvalidArgument(job.Error, job.Desc)
	}

	fmt.Println("job.PersistentID", job.PersistentID)

	var statusCode int
	for {
		statusCode, err = s.GetQiQiuJobStatus(ctx, job.PersistentID)
		if err != nil {
			return "", err
		}

		if statusCode == int(ProcessingWithSuccess) || statusCode == int(Failed) {
			break
		}

		time.Sleep(time.Second * 2)
	}

	if statusCode == int(Failure) {
		return "", ierr.InvalidArgument("视频转码失败", "视频转码失败")
	}

	return newKey, nil
}

// VideoTranscodingV2 视频转码v2版本
// 会根据视频的码率判断对应的转码质量，进行转码保证转码质量
// 如果需要开启兼容Android 会备份一份 1080p 封装格式为mp4的视频
func (s *QiNiu) VideoTranscodingV2(ctx context.Context, key string, opts ...VideoTranscodingOption) (string, error) {
	vOpts := &VideoTranscodingOptions{}
	for _, opt := range opts {
		opt(vOpts)
	}

	vInfo, err := s.GetVideoInfo(key)
	if err != nil {
		return "", err
	}

	needTranscoding := false
	if vOpts.SmtQuality == SmtQualityAutoCalculate {
		// 如果ok 表示视频码率本来就比较小，转码意义不大
		quality, ok := calculateSMTQuality(vInfo.Format.BitRate, vOpts.SmtQualityOffset)
		if ok {
			vOpts.SmtQuality = quality
			needTranscoding = true
		} else {
			needTranscoding = false
			vOpts.SmtQuality = SmtQuality7
		}
	}

	elements := strings.Split(key, ".")
	if len(elements) > 2 {
		msg := fmt.Sprintf("无效文件key: %s", key)
		return "", ierr.InvalidArgument(msg, msg)
	}
	keyPrefix := ""
	keyExt := ""
	keySplit := strings.Split(key, ".")
	if len(keySplit) == 2 {
		keyPrefix = keySplit[0]
		keyExt = keySplit[1]
	} else if len(keySplit) == 1 {
		keyPrefix = keySplit[0]
	}

	newKey := fmt.Sprintf("%s-%d_tc", keyPrefix, time.Now().Unix())
	if len(elements) == 2 {
		newKey = fmt.Sprintf("%s-%d_tc.%s", keyPrefix, time.Now().Unix(), keyExt)
	}

	if vOpts.Format == "" {
		if keyExt != "" {
			vOpts.Format = keyExt
		} else {
			vOpts.Format = "mp4"
		}
	}

	fmt.Println("newKey: ", newKey, "quality", vOpts.SmtQuality)

	if needTranscoding {
		saveAs := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", s.cfg.Bucket, newKey)))
		url := fmt.Sprintf(
			"https://api.qiniu.com/pfop?bucket=%s&key=%s&fops=avthumb/%s/vcodec/libx264/avsmart/1/hr/1/smtQuality/%d|saveas/%s",
			s.cfg.Bucket,
			key, vOpts.Format,
			vOpts.SmtQuality,
			saveAs,
		)

		resKey, err := s.doVideoTranscoding(ctx, url, newKey)
		if err != nil {
			return "", err
		}

		if !vOpts.CompatibleAndroid {
			return resKey, nil
		}
	}

	compatibleAndroidKey := fmt.Sprintf("%s-1080p.%s", keyPrefix, "mp4")
	// 兼容安卓: 宽 1080 高 等比缩放 压缩质量同上
	if w := vInfo.GetWidth(); w > 1080 || (vOpts.Format != "mp4" && vOpts.Format != "gif") {
		if w > 1080 {
			w = 1080
		}

		saveAs := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", s.cfg.Bucket, compatibleAndroidKey)))
		url := fmt.Sprintf(
			"https://api.qiniu.com/pfop?bucket=%s&key=%s&fops=avthumb/%s/vcodec/libx264/s/%dx/avsmart/1/smtQuality/%d|saveas/%s",
			s.cfg.Bucket,
			key, "mp4", w,
			vOpts.SmtQuality,
			saveAs,
		)
		caResKey, err := s.doVideoTranscoding(ctx, url, compatibleAndroidKey)
		if err != nil {
			fmt.Println("compatible android error:", err.Error())
		} else {
			fmt.Println("compatible android url:", fmt.Sprintf("%s/%s", s.cfg.Url, caResKey))
		}
	}

	if needTranscoding {
		return newKey, nil
	}

	return key, nil
}

func (s *QiNiu) getVideoInfo(url string) (*VideoInfo, error) {
	rsp, err := http.Get(url + "?avinfo")
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()
	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		return nil, err
	}
	var ret VideoInfo
	err = json.Unmarshal(body, &ret)
	if err != nil {
		return nil, err
	}
	return &ret, nil
}

// 查询任务执行状态
func (s *QiNiu) GetQiQiuJobStatus(ctx context.Context, jobID string) (int, error) {
	u := fmt.Sprintf("http://api.qiniu.com/status/get/prefop?id=%s", jobID)
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, u, strings.NewReader(""))
	if err != nil {
		return 0, err
	}
	rsp, err := http.DefaultClient.Do(r)
	if err != nil {
		return 0, ierr.InvalidArgument("fops处理结果查询请求发送失败", "fops处理结果查询请求发送失败")
	}
	body, err := io.ReadAll(rsp.Body)
	if err != nil {
		return 0, err
	}
	var jobStatus struct {
		Code  int    `json:"code"`
		Error string `json:"error"`
	}
	err = json.Unmarshal(body, &jobStatus)
	if err != nil {
		return 0, err
	}

	if jobStatus.Error != "" {
		return 0, ierr.InvalidArgument(jobStatus.Error, jobStatus.Error)
	}

	return jobStatus.Code, nil
}

type VideoInfo struct {
	Streams []struct {
		CodecType string `json:"codec_type"`
		Width     int64  `json:"width"`
		Height    int64  `json:"height"`
	} `json:"streams"`
	Format struct {
		Duration json.Number `json:"duration"`
		Size     json.Number `json:"size"`
		BitRate  json.Number `json:"bit_rate"`
	} `json:"format"`
}

func (s *VideoInfo) GetWidth() int64 {
	for _, st := range s.Streams {
		if st.CodecType == "video" {
			return st.Width
		}
	}
	return 0
}

func (s *VideoInfo) GetHeight() int64 {
	for _, st := range s.Streams {
		if st.CodecType == "video" {
			return st.Height
		}
	}
	return 0
}

func (s *VideoInfo) GetDuration() int64 {
	v, _ := s.Format.Duration.Int64()
	return v
}

// calculateSMTQuality 根据视频信息，计算视频压缩质量
func calculateSMTQuality(bitRate json.Number, offset int) (SmtQuality, bool) {
	rateThreshold := float64(512 * 1024 * 8) // 4194304 bps => 1s传输的视频大小 0.5MB

	curBitRate := formatJsonNumber(bitRate)
	if curBitRate < rateThreshold {
		return 0, false
	}

	quality := math.Ceil(rateThreshold/curBitRate*10) - 1 + float64(offset)
	if quality > 9 {
		return SmtQuality9, true
	}

	if quality < 0 {
		return SmtQuality0, true
	}

	return SmtQuality(quality), true
}

func formatJsonNumber(n json.Number) float64 {
	i, _ := n.Float64()

	return i
}

// VideoTranscodingOptions 对七牛视频转码部分参数封装主要应对ugc视频转码
type VideoTranscodingOptions struct {
	CompatibleAndroid bool       // 是否备份兼容Android android 对视频兼容性表较低 将转码备份一份android单独使用的视频
	Format            string     // 视频封装格式，不指定将获取视频后缀
	SmtQuality        SmtQuality // 视频压缩锐智转码质量
	SmtQualityOffset  int        // 视频压缩锐智转码质量偏移量；仅当SmtQuality为SmtQualityAutoCalculate时生效，即自动计算后的质量+偏移量为最终压缩质量
}

type VideoTranscodingOption func(options *VideoTranscodingOptions)

func WithCompatibleAndroid(compatibleAndroid bool) VideoTranscodingOption {
	return func(options *VideoTranscodingOptions) {
		options.CompatibleAndroid = compatibleAndroid
	}
}

func WithFormat(format string) VideoTranscodingOption {
	return func(options *VideoTranscodingOptions) {
		options.Format = format
	}
}

func WithSmtQuality(quality SmtQuality) VideoTranscodingOption {
	return func(options *VideoTranscodingOptions) {
		options.SmtQuality = quality
	}
}

func WithSmtQualityOffset(offset int) VideoTranscodingOption {
	return func(options *VideoTranscodingOptions) {
		options.SmtQualityOffset = offset
	}
}

type SmtQuality int

const (
	SmtQualityAutoCalculate SmtQuality = -8 // 根据视频码率计算，自定义的值
	SmtQualityNegative7     SmtQuality = -7
	SmtQualityNegative6     SmtQuality = -6
	SmtQualityNegative5     SmtQuality = -5
	SmtQualityNegative4     SmtQuality = -4
	SmtQualityNegative3     SmtQuality = -3
	SmtQualityNegative2     SmtQuality = -2
	SmtQualityNegative1     SmtQuality = -1
	SmtQuality0             SmtQuality = 0
	SmtQuality1             SmtQuality = 1
	SmtQuality2             SmtQuality = 2
	SmtQuality3             SmtQuality = 3
	SmtQuality4             SmtQuality = 4
	SmtQuality5             SmtQuality = 5
	SmtQuality6             SmtQuality = 6
	SmtQuality7             SmtQuality = 7
	SmtQuality8             SmtQuality = 8
	SmtQuality9             SmtQuality = 9
)
