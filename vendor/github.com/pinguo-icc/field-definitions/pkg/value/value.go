package value

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/pinguo-icc/field-definitions/api"
	"github.com/pinguo-icc/go-base/v2/ierr"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/bsontype"
	"google.golang.org/protobuf/encoding/protojson"
)

var pbJSONMarshalOptions = protojson.MarshalOptions{
	UseEnumNumbers:  true,
	EmitUnpopulated: true,
}

func (el *ElementSet) MarshalJSON() ([]byte, error) {
	buf := bytes.NewBuffer(nil)
	buf.Grow(512)
	buf.WriteRune('{')

	for i, e := range el.Set {
		if i > 0 {
			buf.WriteRune(',')
		}

		vb, err := json.Marshal(e.Value)
		if err != nil {
			return nil, err
		}
		buf.WriteRune('"')
		buf.WriteString(e.Code)
		buf.WriteString(`":`)
		buf.Write(vb)
	}
	buf.WriteRune('}')

	return buf.Bytes(), nil
}

func (ell *ElementSetList) MarshalJSON() ([]byte, error) {
	return json.Marshal(ell.GetList())
}

func (v *Value) MarshalJSON() ([]byte, error) {
	switch val := v.Value.(type) {
	case *Value_StringValue:
		return json.Marshal(val.StringValue)
	case *Value_IntegerValue:
		return []byte(strconv.FormatInt(val.IntegerValue, 10)), nil
	case *Value_StringList:
		return json.Marshal(val.StringList.GetList())
	case *Value_BoolValue:
		if val.BoolValue {
			return []byte("true"), nil
		}
		return []byte("false"), nil
	case *Value_DatetimeRange:
		return []byte(fmt.Sprintf(`{"begin":%d,"end":%d}`, val.DatetimeRange.Begin, val.DatetimeRange.End)), nil
	case *Value_NumberList:
		b := bytes.NewBuffer(nil)
		b.WriteByte('[')
		list := val.NumberList.GetList()
		for i := range list {
			if i > 0 {
				b.WriteRune(',')
			}
			s := strconv.FormatFloat(list[i], 'f', -1, 64)
			b.WriteString(s)
		}
		b.WriteByte(']')
		return b.Bytes(), nil
	case *Value_ClientLocaleValue:
		return pbJSONMarshalOptions.Marshal(val.ClientLocaleValue)
	case *Value_ClientVersionValue:
		b := bytes.NewBuffer(nil)
		b.WriteRune('{')

		vals := val.ClientVersionValue.GetValue()
		var i int
		for k := range vals {
			cv, err := pbJSONMarshalOptions.Marshal(vals[k])
			if err != nil {
				return nil, err
			}

			if i > 0 {
				b.WriteRune(',')
			}

			b.WriteRune('"')
			b.WriteString(k)
			b.WriteString(`":`)
			b.Write(cv)
			i++
		}

		b.WriteRune('}')
		return b.Bytes(), nil
	case *Value_FileValue:
		switch fv := val.FileValue.GetValue().(type) {
		case *FileValue_Api_:
			return json.Marshal(uploadItemAPI{
				URL:    fv.Api.GetUrl(),
				Size:   fv.Api.GetSize(),
				Expire: fv.Api.GetExpire(),
				Ext:    fv.Api.GetExt(),
			})
		case *FileValue_Backend_:
			return json.Marshal(uploadItemBackend{
				uploadItemAPI: uploadItemAPI{
					URL:    fv.Backend.GetUrl(),
					Size:   fv.Backend.GetSize(),
					Expire: fv.Backend.GetExpire(),
					Ext:    fv.Backend.GetExt(),
				},
				URI:       fv.Backend.GetUri(),
				IsPrivate: fv.Backend.GetIsPrivate(),
			})
		}
	case *Value_ImageValue:
		switch iv := val.ImageValue.Value.(type) {
		case *ImageValue_Api_:
			return json.Marshal(imageValueAPI{
				uploadItemAPI: uploadItemAPI{
					URL:    iv.Api.GetUrl(),
					Size:   iv.Api.GetSize(),
					Expire: iv.Api.GetExpire(),
					Ext:    iv.Api.GetExt(),
				},
				widthHeight: widthHeight{
					Width:  iv.Api.GetWidth(),
					Height: iv.Api.GetHeight(),
				},
			})
		case *ImageValue_Backend_:
			return json.Marshal(imageValueBackend{
				uploadItemBackend: uploadItemBackend{
					uploadItemAPI: uploadItemAPI{
						URL:    iv.Backend.GetUrl(),
						Size:   iv.Backend.GetSize(),
						Expire: iv.Backend.GetExpire(),
						Ext:    iv.Backend.GetExt(),
					},
					URI:       iv.Backend.GetUri(),
					IsPrivate: iv.Backend.GetIsPrivate(),
				},
				widthHeight: widthHeight{
					Width:  iv.Backend.GetWidth(),
					Height: iv.Backend.GetHeight(),
				},
			})
		}
	case *Value_VideoValue:
		switch vv := val.VideoValue.Value.(type) {
		case *VideoValue_Api_:
			return json.Marshal(videoValueAPI{
				uploadItemAPI: uploadItemAPI{
					URL:    vv.Api.GetUrl(),
					Size:   vv.Api.GetSize(),
					Expire: vv.Api.GetExpire(),
					Ext:    vv.Api.GetExt(),
				},
				widthHeight: widthHeight{
					Width:  vv.Api.GetWidth(),
					Height: vv.Api.GetHeight(),
				},
			})
		case *VideoValue_Backend_:
			return json.Marshal(videoValueBackend{
				uploadItemBackend: uploadItemBackend{
					uploadItemAPI: uploadItemAPI{
						URL:    vv.Backend.GetUrl(),
						Size:   vv.Backend.GetSize(),
						Expire: vv.Backend.GetExpire(),
						Ext:    vv.Backend.GetExt(),
					},
					URI:       vv.Backend.GetUrl(),
					IsPrivate: vv.Backend.GetIsPrivate(),
				},
				widthHeight: widthHeight{
					Width:  vv.Backend.GetWidth(),
					Height: vv.Backend.GetHeight(),
				},
			})
		}
	case *Value_GotoLink:
		switch vv := val.GotoLink.Value.(type) {
		case *GotoLink_Api_:
			return pbJSONMarshalOptions.Marshal(vv.Api)
		case *GotoLink_Backend_:
			return pbJSONMarshalOptions.Marshal(vv.Backend)
		}
	case *Value_ElementSetList:
		els := val.ElementSetList.GetList()
		if els == nil {
			els = []*ElementSet{}
		}
		return json.Marshal(els)
	case *Value_IntegerList:
		return json.Marshal(val.IntegerList.GetList())
	case *Value_BoolList:
		return json.Marshal(val.BoolList.GetList())
	case *Value_WithPackInfo:
		apiPackInfo := val.WithPackInfo.GetPackInfo()
		items := val.WithPackInfo.GetItems()
		packInfo := new(PackInfo)
		if items == nil {
			items = []*ElementSet{}
		}
		if apiPackInfo == nil {
			packInfo = nil
		} else {
			packInfo = &PackInfo{
				Url:    apiPackInfo.Url,
				Size:   apiPackInfo.Size,
				Exe:    apiPackInfo.Ext,
				Expire: apiPackInfo.Expire,
			}
		}
		return json.Marshal(withPackInfo{
			PackInfo: packInfo,
			Items:    items,
		})
	case *Value_FloatValue:
		return []byte(strconv.FormatFloat(val.FloatValue, 'f', -1, 64)), nil
	}

	return nil, errors.New("fieldDefinitions.value: invalid value type")
}

func (v *Value) MarshalBSONValue() (bsontype.Type, []byte, error) {
	switch val := v.Value.(type) {
	case *Value_StringValue:
		return bson.MarshalValue(val.StringValue)
	case *Value_IntegerValue:
		return bson.MarshalValue(val.IntegerValue)
	case *Value_StringList:
		return bson.MarshalValue(val.StringList.GetList())
	case *Value_BoolValue:
		return bson.MarshalValue(val.BoolValue)
	case *Value_DatetimeRange:
		return bson.MarshalValue(val.DatetimeRange)
	case *Value_NumberList:
		return bson.MarshalValue(val.NumberList.GetList())
	case *Value_ClientLocaleValue:
		return bson.MarshalValue(val.ClientLocaleValue)
	case *Value_ClientVersionValue:
		return bson.MarshalValue(val.ClientVersionValue.Value)
	case *Value_FileValue:
		switch fv := val.FileValue.GetValue().(type) {
		case *FileValue_Api_:
			return bson.MarshalValue(fv.Api)
		case *FileValue_Backend_:
			return bson.MarshalValue(fv.Backend)
		}
	case *Value_ImageValue:
		switch iv := val.ImageValue.Value.(type) {
		case *ImageValue_Api_:
			return bson.MarshalValue(iv.Api)
		case *ImageValue_Backend_:
			return bson.MarshalValue(iv.Backend)
		}
	case *Value_VideoValue:
		switch vv := val.VideoValue.Value.(type) {
		case *VideoValue_Api_:
			return bson.MarshalValue(vv.Api)
		case *VideoValue_Backend_:
			return bson.MarshalValue(vv.Backend)
		}
	case *Value_GotoLink:
		switch vv := val.GotoLink.Value.(type) {
		case *GotoLink_Api_:
			return bson.MarshalValue(vv.Api)
		case *GotoLink_Backend_:
			return bson.MarshalValue(vv.Backend)
		}
	case *Value_ElementSetList:
		els := val.ElementSetList.GetList()
		if els == nil {
			els = []*ElementSet{}
		}
		return bson.MarshalValue(els)
	case *Value_FloatValue:
		return bson.MarshalValue(val.FloatValue)
	}

	return bsontype.Null, nil, errors.New("fieldDefinitions.api: invalid value type")
}

func (e *Element) MarshalBSONValue() (bsontype.Type, []byte, error) {
	return bson.MarshalValue(bson.D{{Key: e.Code, Value: e.Value}})
}

func (es *ElementSet) MarshalBSONValue() (bsontype.Type, []byte, error) {
	docs := make(bson.D, len(es.Set))
	for i := range es.Set {
		docs[i] = bson.E{Key: es.Set[i].Code, Value: es.Set[i].Value}
	}
	return bson.MarshalValue(docs)
}

type ValueBuilderScenario int

const (
	ValueBuilderForAPI ValueBuilderScenario = iota
	ValueBuilderForBackend
)

type ValueFactory struct {
	scenario ValueBuilderScenario
	encoder  map[string]func(*api.Field, any) (*Element, error)
}

func NewValueFactory(s ValueBuilderScenario) *ValueFactory {
	return &ValueFactory{
		scenario: s,
		encoder:  make(map[string]func(*api.Field, any) (*Element, error)),
	}
}

func (vFac *ValueFactory) RegisterEncoder(code string, encoder func(*api.Field, any) (*Element, error)) {
	vFac.encoder[code] = encoder
}

// TODO
func (vFac *ValueFactory) Element(field *api.Field, v any) (*Element, error) {
	if encoder, ok := vFac.encoder[field.Code]; ok {
		return encoder(field, v)
	}

	var val isValue_Value
	ele := &Element{Code: field.Code}
	if field.IsSystematized {
		switch field.SysFieldType {
		case api.SystemFieldType_Name, api.SystemFieldType_Summary, api.SystemFieldType_SystemText:
			val = &Value_StringValue{StringValue: v.(string)}
		case api.SystemFieldType_ValidDuration:
			if m, ok := v.(map[string]any); ok {
				begin, _, err := acquireValueFromMap(m, "begin", anyToInt64)
				if err != nil {
					return nil, err
				}
				end, _, err := acquireValueFromMap(m, "end", anyToInt64)
				if err != nil {
					return nil, err
				}
				val = &Value_DatetimeRange{DatetimeRange: &DatetimeRange{
					Begin: begin,
					End:   end,
				}}
			} else {
				return nil, fmt.Errorf("can not convert %#v to DatetimeRange", v)
			}
		case api.SystemFieldType_Platform:
			if list, ok := v.([]any); ok {
				s, err := sliceConvert(list, anyToString)
				if err != nil {
					return nil, err
				}
				val = &Value_StringList{StringList: &StringList{List: s}}
			} else {
				return nil, fmt.Errorf("can not convert %#v to StringList", v)
			}
		case api.SystemFieldType_Vip:
			var b bool
			switch v := v.(type) {
			case bool:
				b = v
			case string:
				b, _ = strconv.ParseBool(v)
			case int, int64, float64:
				b = v == 1
			default:
				return nil, fmt.Errorf("can not convert %#v to bool", v)
			}
			val = &Value_BoolValue{BoolValue: b}
		case api.SystemFieldType_ClientVersion:
			var dst map[string]*ClientVersionValue_Value
			if err := convert(v, &dst); err != nil {
				return nil, err
			}
			val = &Value_ClientVersionValue{ClientVersionValue: &ClientVersionValue{Value: dst}}
		case api.SystemFieldType_ClientLocale:
			var dst ClientLocaleValue
			if err := convert(v, &dst); err != nil {
				return nil, err
			}
			val = &Value_ClientLocaleValue{ClientLocaleValue: &dst}
		case api.SystemFieldType_Priority:
			intVal, err := anyToInt64(v)
			if err != nil {
				return nil, err
			}
			val = &Value_IntegerValue{IntegerValue: intVal}
		case api.SystemFieldType_Parent:
			val = &Value_StringValue{StringValue: v.(string)}
		}
	} else {
		switch field.CustomizedFieldType {
		case api.CustomizedFieldType_Text:
			val = &Value_StringValue{StringValue: ""}
			if s, ok := v.(string); ok {
				val = &Value_StringValue{StringValue: s}
			}
		case api.CustomizedFieldType_NumberRange:
			var cv []float64
			if s, ok := v.([]any); ok {
				for _, sv := range s {
					if f, ok := sv.(float64); ok {
						cv = append(cv, f)
					} else {
						return nil, ierr.InvalidArgument("float assertion failed", "float assertion failed")
					}
				}
			}
			val = &Value_NumberList{NumberList: &NumberList{List: cv}}
		case api.CustomizedFieldType_Number:
			if field.GetNumber().Type == api.CustomizedNumberConfig_Int {
				vv, err := anyToInt64(v)
				if err != nil {
					return nil, err
				}

				val = &Value_IntegerValue{IntegerValue: vv}
			} else {
				vv, err := anyToFloat64(v)
				if err != nil {
					return nil, err
				}

				val = &Value_FloatValue{FloatValue: vv}
			}

		case api.CustomizedFieldType_Datetime:
		case api.CustomizedFieldType_Enumeration:
		case api.CustomizedFieldType_Image:
		case api.CustomizedFieldType_File:
		case api.CustomizedFieldType_MaterialReference:
		case api.CustomizedFieldType_Video:
		case api.CustomizedFieldType_Goto:
		}
	}

	ele.Value = &Value{Value: val}
	return ele, nil
}

func (vFac *ValueFactory) ElementSet(fd *api.FieldsDefinition, vals map[string]any) (*ElementSet, error) {
	eles := make([]*Element, 0, len(fd.Fields))
	for _, field := range fd.Fields {
		ele, err := vFac.Element(field, vals[field.Code])
		if err != nil {
			return nil, err
		}

		eles = append(eles, ele)
	}

	return &ElementSet{Set: eles}, nil
}

func sliceConvert[T, O any](s []T, fn func(T) (O, error)) ([]O, error) {
	r := make([]O, 0, len(s))
	for _, v := range s {
		val, err := fn(v)
		if err != nil {
			return nil, err
		}
		r = append(r, val)
	}
	return r, nil
}

var anyToString = func(v any) (string, error) {
	s, _ := v.(string)
	return s, nil
}

func anyToInt64(v any) (int64, error) {
	switch val := v.(type) {
	case int64:
		return val, nil
	case float64:
		return int64(val), nil
	case int:
		return int64(val), nil
	case int32:
		return int64(val), nil
	}

	return 0, fmt.Errorf("can not convert %#v to int64", v)
}

func anyToFloat64(v any) (float64, error) {
	switch val := v.(type) {
	case int64:
		return float64(val), nil
	case float64:
		return val, nil
	case int:
		return float64(val), nil
	case int32:
		return float64(val), nil
	}

	return 0, fmt.Errorf("can not convert %#v to float64", v)
}

func acquireValueFromMap[T any](m map[string]any, key string, fn func(any) (T, error)) (out T, _ bool, err error) {
	val, ok := m[key]
	if !ok {
		return out, false, nil
	}

	out, err = fn(val)
	return out, true, err
}

func convert(s, dst any) error {
	v, err := json.Marshal(s)
	if err != nil {
		return err
	}

	return json.Unmarshal(v, dst)
}

type uploadItemAPI struct {
	URL    string `json:"url"`
	Size   int64  `json:"size"`
	Expire int64  `json:"expire"`
	Ext    string `json:"ext"`
}

type uploadItemBackend struct {
	uploadItemAPI
	URI       string `json:"uri"`
	IsPrivate bool   `json:"isPrivate"`
}

type (
	imageValueAPI struct {
		uploadItemAPI
		widthHeight
	}

	imageValueBackend struct {
		uploadItemBackend
		widthHeight
	}

	videoValueAPI     imageValueAPI
	videoValueBackend imageValueBackend
)

type widthHeight struct {
	Width  int32 `json:"width"`
	Height int32 `json:"height"`
}

type PackInfo struct {
	Url    string `json:"url"`
	Size   int64  `json:"size"`
	Exe    string `json:"ext"`
	Expire int64  `json:"expire"`
}

type withPackInfo struct {
	PackInfo *PackInfo     `json:"packInfo"`
	Items    []*ElementSet `json:"items"`
}
