package fieldvalue

import (
	"context"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pinguo-icc/go-base/v2/uploader"
	"github.com/pinguo-icc/go-base/v2/uploader/qiniu"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"

	"github.com/pinguo-icc/field-definitions/api"
	"github.com/pinguo-icc/field-definitions/pkg/fdcache"
)

type ParseOption func(*parseOption)

type parseOption struct {
	uploader             *uploader.Uploader
	qiniuCfg             *qiniu.Config
	deletedCode          []string
	containFieldType     int
	platform             string
	noFillDefaultValue   bool // 控制不填充默认值
	customFieldValueType map[api.CustomizedFieldType]int
	systemFieldValueType map[api.SystemFieldType]int
}

func (s *parseOption) Reset() *parseOption {
	s.platform = ""
	s.deletedCode = []string{}
	s.containFieldType = 0
	s.noFillDefaultValue = false
	s.customFieldValueType = nil
	s.systemFieldValueType = nil
	return s
}

// WithPlatform 平台字段过滤
func WithPlatform(platform string) ParseOption {
	return func(po *parseOption) {
		po.platform = platform
	}
}

// WithQiniuCfg 解析url的配置数据
func WithQiniuCfg(qiniuCfg *qiniu.Config) ParseOption {
	return func(po *parseOption) {
		po.qiniuCfg = qiniuCfg
	}
}

// WithUploader 解析url的配置数据
func WithUploader(uploader *uploader.Uploader) ParseOption {
	return func(po *parseOption) {
		po.uploader = uploader
	}
}

// WithDeletedCode 删除掉某些code
func WithDeletedCode(code ...string) ParseOption {
	return func(po *parseOption) {
		po.deletedCode = append(po.deletedCode, code...)
	}
}

// WithContainFieldType 含有的字段类型
// 0: 基础字段和本地化字段、1: 仅基础字段、2:仅本地化字段
func WithContainFieldType(typ int) ParseOption {
	return func(po *parseOption) {
		po.containFieldType = typ
	}
}

func WithNoFillDefaultValue(b bool) ParseOption {
	return func(po *parseOption) {
		po.noFillDefaultValue = b
	}
}

func WithMaterialReferencePackInfo() ParseOption {
	return func(po *parseOption) {
		if po.customFieldValueType == nil {
			po.customFieldValueType = map[api.CustomizedFieldType]int{}
		}

		po.customFieldValueType[api.CustomizedFieldType_MaterialReference] = 14 //FieldValue.PackInfo
	}
}
func WithMaterialReferenceFieldValues() ParseOption {
	return func(po *parseOption) {
		if po.customFieldValueType == nil {
			po.customFieldValueType = map[api.CustomizedFieldType]int{}
		}

		po.customFieldValueType[api.CustomizedFieldType_MaterialReference] = 18 //FieldValue.FieldValues
	}
}

func ParseWithValueGetter(ctx context.Context, fv FieldValueGetter, fd *api.FieldsDefinition, option ...ParseOption) error {
	if _, err := Parse(
		ctx,
		&FieldValues{V: fv.GetBase()},
		fd,
		append(option, WithContainFieldType(1))...); err != nil {
		return err
	}
	for _, l := range fv.GetLocalize() {
		if _, err := Parse(
			ctx,
			&FieldValues{V: l},
			fd,
			append(option, WithContainFieldType(2))...); err != nil {
			return err
		}
	}

	return nil
}

func fulfillFieldType(ctx context.Context, fdType string, fvs *FieldValues, fieldm map[string]*api.Field, opt *parseOption) error {
	// @TODO 从ctx里取慢
	appID, env := denv.EnvFromIncomingContext(ctx)
	if appID == "" {
		appID, env = denv.EnvFromOutgoingContext(ctx)
	}
	keyPrefix := fmt.Sprintf("fd_type_%s_%s_%s_", appID, env, fdType)

	for fk, v := range fvs.V {
		if v == nil || v.Type > 0 {
			continue
		}
		if field, ok := fieldm[fk]; ok {
			if field.IsSystematized {
				if opt.systemFieldValueType != nil {
					if typ, ok := opt.systemFieldValueType[field.SysFieldType]; ok {
						v.Type = int32(typ)

						continue
					}
				}
			} else {
				if opt.customFieldValueType != nil {
					if typ, ok := opt.customFieldValueType[field.CustomizedFieldType]; ok {
						v.Type = int32(typ)

						continue
					}
				}
			}
		}

		t, err := fdcache.FindOrSet(keyPrefix+fk, fdcache.GetTTL(), func() (int32, error) {
			if err := v.resetType(); err != nil {
				return 0, err
			}
			return v.Type, nil
		})
		if err != nil {
			return err
		}
		v.Type = t
	}
	return nil
}

var parseOptionPool = sync.Pool{
	New: func() any {
		return new(parseOption)
	},
}

func Parse(ctx context.Context, fvs *FieldValues, fd *api.FieldsDefinition, option ...ParseOption) (*FieldValues, error) {
	po := parseOptionPool.Get().(*parseOption)
	defer func() {
		parseOptionPool.Put(po.Reset())
	}()
	for _, fn := range option {
		fn(po)
	}

	// 获取需要填充默认值的自定义字段
	fieldm := make(map[string]*api.Field, len(fd.Fields))
	custFields := make([]*api.Field, 0, 10)
	for _, field := range fd.Fields {
		fieldm[field.Code] = field
		if !field.IsSystematized {
			custFields = append(custFields, field)
			if po.platform != "" &&
				field.Platform != api.PlatformType_AllPlatform &&
				!strings.EqualFold(api.PlatformType_name[int32(field.Platform)], po.platform) {
				po.deletedCode = append(po.deletedCode, field.Code)
			}
		}
	}

	defaultFields := custFields
	switch po.containFieldType {
	case 1:
		{
			defaultFields = []*api.Field{}
			for _, v := range custFields {
				if !v.IsLocalized {
					defaultFields = append(defaultFields, v)
				}
			}
		}
	case 2:
		{
			defaultFields = []*api.Field{}
			for _, v := range custFields {
				if v.IsLocalized {
					defaultFields = append(defaultFields, v)
				}
			}
		}
	}
	if !po.noFillDefaultValue {
		// 填充缺少的字段并设置默认值
		for _, field := range defaultFields {
			if fv, ok := fvs.V[field.Code]; !ok {
				dv, err := GetDefaultFieldValue(field)
				if err != nil {
					return nil, err
				}
				fvs.V[field.Code] = dv
			} else if fv.Type == 0 { // 对于已经设置过类型的字段，肯定是有正确的值的
				fvals := findNoNilValue(fv)
				if len(fvals) != 1 {
					dv, err := GetDefaultFieldValue(field)
					if err != nil {
						return nil, err
					}
					fvs.V[field.Code] = dv
				}
			}
		}
	}

	// 填充url
	if po.uploader != nil {
		if err := parseURL(fvs, fd, po.uploader, po.qiniuCfg); err != nil {
			return nil, err
		}
	}
	// 时间段(int64数组)转Period
	for _, field := range fd.Fields {
		if !field.IsSystematized &&
			field.CustomizedFieldType == api.CustomizedFieldType_Datetime &&
			field.GetDatetime().Type == api.CustomizedDatetimeConfig_Range {
			fv, ok := fvs.V[field.Code]
			if ok && len(fv.GetNumberIntArray()) == 2 {
				fvs.V[field.Code] = &FieldValue{Period: &Period{Begin: fv.GetNumberIntArray()[0], End: fv.GetNumberIntArray()[1]}}
			} else if ok {
				if fv.GetPeriod() != nil {
					continue
				}
				fvs.V[field.Code] = &FieldValue{Period: &Period{Begin: 0, End: 0}}
			}
		}
	}
	// 删除字段
	if len(po.deletedCode) > 0 {
		for _, v := range po.deletedCode {
			delete(fvs.V, v)
		}
	}

	err := fulfillFieldType(ctx, fd.Id, fvs, fieldm, po)
	if err != nil {
		return nil, err
	}

	return fvs, nil
}

func parseURL(fvs *FieldValues, fd *api.FieldsDefinition, ud *uploader.Uploader, cfg *qiniu.Config) error {
	if ud == nil {
		return nil
	}
	for _, field := range fd.Fields {
		if field.IsSystematized {
			continue
		}
		fv, ok := fvs.V[field.Code]
		if !ok {
			continue
		}
		switch field.CustomizedFieldType {
		case api.CustomizedFieldType_File:
			{
				val := fv.GetFile()
				if val != nil {
					if err := val.FillURL(ud, cfg); err != nil {
						return err
					}
				}
			}
		case api.CustomizedFieldType_Image:
			{
				val := fv.GetImage()
				if val != nil {
					if err := val.FillURL(ud, cfg); err != nil {
						return err
					}
				}
			}
		case api.CustomizedFieldType_Video:
			{
				val := fv.GetVideo()
				if val != nil {
					if err := val.FillURL(ud, cfg); err != nil {
						return err
					}
				}
			}
		case api.CustomizedFieldType_MaterialReference:
			{
				rval := fv.GetReference()
				pval := fv.GetPackInfo()
				if rval != nil {
					if err := rval.FillURL(ud, cfg); err != nil {
						return err
					}
				} else if pval != nil {
					if err := pval.FillURL(ud, cfg); err != nil {
						return err
					}
				}
			}
		}
	}

	return nil
}

func fillURL(uri string, isPrivate bool, ud *uploader.Uploader) (string, int64, error) {
	if ud == nil || uri == "" {
		return "", 0, nil
	}

	opt := &uploader.ParseOptions{
		IsPrivate:     isPrivate,
		PrivateExpire: time.Hour,
	}

	ret, err := ud.ParseURIWithOptions(uri, opt)
	if err != nil {
		return "", 0, err
	}
	expiredAt := int64(0)
	if isPrivate {
		expiredAt = int64(opt.PrivateExpire / time.Second)
	}

	return ret.Url, expiredAt, nil
}

func (f *File) FillURL(ud *uploader.Uploader, cfg *qiniu.Config) error {
	if f == nil || f.Uri == "" {
		return nil
	}
	return ParseQiNiuUrl(ud, cfg, f)
}

func (f *Image) FillURL(ud *uploader.Uploader, cfg *qiniu.Config) error {
	if f == nil || f.Uri == "" {
		return nil
	}
	return ParseQiNiuUrl(ud, cfg, f)
}

func (f *Video) FillURL(ud *uploader.Uploader, cfg *qiniu.Config) error {
	if f == nil || f.Uri == "" {
		return nil
	}
	if err := ParseQiNiuUrl(ud, cfg, f); err != nil {
		return err
	}
	if f.Screenshot != nil {
		return f.Screenshot.FillURL(ud, cfg)
	}
	return nil
}

func (f *Reference) FillURL(ud *uploader.Uploader, cfg *qiniu.Config) error {
	if f == nil || f.PackInfo == nil {
		return nil
	}

	for _, v := range f.PackInfo {
		ParseQiNiuUrl(ud, cfg, v)
	}
	return nil
}

func (f *PackInfo) FillURL(ud *uploader.Uploader, cfg *qiniu.Config) error {
	if f == nil || f.PackInfo == nil {
		return nil
	}

	return f.PackInfo.FillURL(ud, cfg)
}

// 反射遍历所有字段不为nil的字段
// 然后获取tag里面的数字并给FieldValue的Type字段设置值
func (fv *FieldValue) resetType() error {
	if fv == nil {
		return nil
	}
	tf := reflect.TypeOf(fv).Elem()
	vf := reflect.ValueOf(fv).Elem()
	fieldNumer := 0
	for i := 0; i < tf.NumField(); i++ {
		vffield := vf.Field(i)
		tffield := tf.Field(i)
		if !vffield.CanInterface() || tffield.Name == "Type" || vffield.IsNil() {
			continue
		}
		num, err := strconv.ParseInt(strings.SplitN(tffield.Tag.Get("protobuf"), ",", 3)[1], 10, 32)
		if err != nil {
			return err
		}
		fieldNumer = int(num)
	}
	fv.Type = int32(fieldNumer)

	return nil
}
