package param

import (
	"strconv"
	"strings"
)

const (
	PGAppID         = "PG-AppID"
	PGPlatform      = "PG-Platform"
	PGTime          = "PG-Time"
	PGUserID        = "PG-UserID"
	PGUserToken     = "PG-UserToken"
	PGAppVersion    = "PG-AppVersion"
	PGOSVersion     = "PG-OSVersion"
	PGModel         = "PG-Model"
	PGEID           = "PG-EID"
	PGFA            = "PG-FA"
	PGFV            = "PG-FV"
	PGAID           = "PG-AID"
	PGOAID          = "PG-OAID"
	PGAAID          = "PG-AAID"
	PGLL            = "PG-LL"
	PGChannel       = "PG-Channel"
	PGInitStamp     = "PG-InitStamp"
	PGUpgradeStamp  = "PG-UpgradeStamp"
	PGDensity       = "PG-Density"
	PGScreenSize    = "PG-ScreenSize"
	PGLanguage      = "PG-Language"
	PGUtcOffset     = "PG-UtcOffset"
	PGNetwork       = "PG-Network"
	PGLocale        = "PG-Locale"
	PGENCH          = "PG-ENCH"
	PGENCB          = "PG-ENCB"
	PGSign          = "PG-Sign"
	PGDebug         = "PG-Debug"
	PGDataEnv       = "PG-DataEnv"
	PGEtag          = "PG-Etag"
	PGRegion        = "PG-Region"
	PGStoreID       = "PG-StoreID"
	PGEmployeeID    = "PG-EmployeeID"
	MockGrayRatio   = "PG-Mock-GrayRatio"
	MockUserGroupID = "PG-Mock-UserGroupID"
	MockVipStatus   = "PG-Mock-VipStatus"
	MockOriginData  = "PG-Mock-OriginData"
	MockCustomParam = "PG-Mock-CustomParam"
)

// New 获取公共参数对象
// headers 请求header map
func New(headers map[string]string) *CommonParam {
	lowerHeaders := make(map[string]string)
	for k, v := range headers {
		lowerHeaders[strings.ToLower(k)] = v
	}

	ll := stringParam(lowerHeaders, formatField(PGLL))
	lls := strings.Split(ll, ",")
	longitude, latitude := "", ""
	if len(lls) > 1 {
		longitude = lls[0]
		latitude = lls[1]
	}

	return &CommonParam{
		AppID:           stringParam(lowerHeaders, formatField(PGAppID)),
		Platform:        stringParam(lowerHeaders, formatField(PGPlatform)),
		ReqTime:         int64Param(lowerHeaders, formatField(PGTime)),
		UserID:          stringParam(lowerHeaders, formatField(PGUserID)),
		UserToken:       stringParam(lowerHeaders, formatField(PGUserToken)),
		AppVersion:      stringParam(lowerHeaders, formatField(PGAppVersion)),
		OSVersion:       stringParam(lowerHeaders, formatField(PGOSVersion)),
		Model:           stringParam(lowerHeaders, formatField(PGModel)),
		EID:             stringParam(lowerHeaders, formatField(PGEID)),
		IDFA:            stringParam(lowerHeaders, formatField(PGFA)),
		IDFV:            stringParam(lowerHeaders, formatField(PGFV)),
		AID:             stringParam(lowerHeaders, formatField(PGAID)),
		OAID:            stringParam(lowerHeaders, formatField(PGOAID)),
		AAID:            stringParam(lowerHeaders, formatField(PGAAID)),
		Longitude:       longitude,
		Latitude:        latitude,
		Channel:         stringParam(lowerHeaders, formatField(PGChannel)),
		InitStamp:       int64Param(lowerHeaders, formatField(PGInitStamp)),
		UpgradeStamp:    int64Param(lowerHeaders, formatField(PGUpgradeStamp)),
		UtcOffset:       intParam(lowerHeaders, formatField(PGUtcOffset)),
		Density:         intParam(lowerHeaders, formatField(PGDensity)),
		ScreenSize:      stringParam(lowerHeaders, formatField(PGScreenSize)),
		Language:        stringParam(lowerHeaders, formatField(PGLanguage)),
		Locale:          stringParam(lowerHeaders, formatField(PGLocale)),
		EncHeader:       intParam(lowerHeaders, formatField(PGENCH)),
		EncBody:         intParam(lowerHeaders, formatField(PGENCB)),
		Sign:            stringParam(lowerHeaders, formatField(PGSign)),
		Debug:           intParam(lowerHeaders, formatField(PGDebug)),
		MockGrayRatio:   intOParam(lowerHeaders, formatField(MockGrayRatio)),
		MockUserGroupID: stringParam(lowerHeaders, formatField(MockUserGroupID)),
		MockVipStatus:   stringParam(lowerHeaders, formatField(MockVipStatus)),
		MockOriginData:  stringParam(lowerHeaders, formatField(MockOriginData)),
		MockCustomParam: stringParam(lowerHeaders, formatField(MockCustomParam)),
		DataEnv:         stringParam(lowerHeaders, formatField(PGDataEnv)),
		PGEtag:          stringOParam(lowerHeaders, formatField(PGEtag)),
		Region:          stringParam(lowerHeaders, formatField(PGRegion)),
		StoreID:         stringParam(lowerHeaders, formatField(PGStoreID)),
		EmployeeID:      stringParam(lowerHeaders, formatField(PGEmployeeID)),
	}
}

func formatField(field string) string {
	return strings.ToLower(field)
}

func stringParam(headers map[string]string, key string) string {
	return headers[key]
}

func stringOParam(headers map[string]string, key string) *string {
	if v, has := headers[key]; has {
		return &v
	}

	return nil
}

func int64Param(headers map[string]string, key string) int64 {
	v, has := headers[key]
	if !has {
		return 0
	}
	vv, _ := strconv.ParseInt(v, 10, 64)
	return vv

}

func intParam(headers map[string]string, key string) int {
	v, has := headers[key]
	if !has {
		return 0
	}
	vv, _ := strconv.Atoi(v)
	return vv

}

func intOParam(headers map[string]string, key string) *int {
	v, has := headers[key]
	if !has || v == "" {
		return nil
	}
	vv, _ := strconv.Atoi(v)
	return &vv

}

// 参数值均为解密后的
type CommonParam struct {
	AppID           string
	Platform        string
	ReqTime         int64
	UserID          string
	UserToken       string
	AppVersion      string
	OSVersion       string
	Model           string
	EID             string // 设备id,品果自动生成
	IDFA            string // iOS idfa
	IDFV            string // iOS idfv
	AID             string // 只限Android，Android Id
	OAID            string // 只限Android，Android Id
	AAID            string // 只限Android, Android Advertiser ID
	Longitude       string
	Latitude        string
	Channel         string
	InitStamp       int64
	UpgradeStamp    int64
	UtcOffset       int
	Density         int
	ScreenSize      string
	Language        string
	Locale          string
	EncHeader       int // 1: 加密header 指定加密的字段
	EncBody         int // 1: 加密body
	Sign            string
	Debug           int
	MockGrayRatio   *int
	MockOriginData  string
	DataEnv         string
	MockUserGroupID string
	MockVipStatus   string
	PGEtag          *string
	Region          string
	MockCustomParam string
	StoreID         string
	EmployeeID      string
}

type CommonParamField struct {
	Name          string // 名字
	Required      bool   // 是必传
	Cryptographic bool   // 是否加密
}

func CommonParamFields() [33]*CommonParamField {
	return [33]*CommonParamField{
		{Name: PGAppID, Required: true},
		{Name: PGPlatform, Required: true},
		{Name: PGTime, Required: true},
		{Name: PGUserID},
		{Name: PGUserToken},
		{Name: PGAppVersion, Required: true},
		{Name: PGOSVersion, Required: true},
		{Name: PGModel, Required: true},
		{Name: PGEID, Required: true, Cryptographic: true},
		{Name: PGFA, Cryptographic: true},
		{Name: PGFV, Cryptographic: true},
		{Name: PGAID, Cryptographic: true},
		{Name: PGOAID, Cryptographic: true},
		{Name: PGAAID, Cryptographic: true},
		{Name: PGLL, Cryptographic: true},
		{Name: PGChannel, Required: true},
		{Name: PGInitStamp, Required: true},
		{Name: PGUpgradeStamp, Required: true},
		{Name: PGDensity},
		{Name: PGScreenSize, Required: true},
		{Name: PGLanguage, Required: true},
		{Name: PGUtcOffset, Required: true},
		{Name: PGNetwork, Required: true},
		{Name: PGLocale, Required: true},
		{Name: PGENCH, Required: true},
		{Name: PGENCB, Required: true},
		{Name: PGSign, Required: true},
		{Name: PGDebug},
		{Name: PGDataEnv},
		{Name: PGEtag},
		{Name: PGRegion},
		{Name: PGStoreID},
		{Name: PGEmployeeID},
	}

}
