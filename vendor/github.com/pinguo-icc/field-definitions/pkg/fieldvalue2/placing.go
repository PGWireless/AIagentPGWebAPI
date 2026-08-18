package fieldvalue2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

var packInfoField = "packInfo"

func isPackInfoIsNull(key string) bool {
	return key == packInfoField
}

func (x *Period) MarshalJSON() ([]byte, error) {
	type period struct {
		Begin int64 `json:"begin"`
		End   int64 `json:"end"`
	}

	return json.Marshal(&period{x.Begin, x.End})
}

// MFieldValue 重写序列化
func (v *MFieldValue) MarshalJSON() ([]byte, error) {
	vb, _, err := v.Placing("")
	if err != nil {
		return nil, err
	}

	return vb, nil
}

func (v *MFieldValue) Placing(key string) ([]byte, bool, error) {
	if v == nil {
		return []byte("null"), true, nil
	}

	keys := []string{}
	for k := range v.V {
		keys = append(keys, k)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		return keys[i] < keys[j]
	})

	buf := bytes.NewBuffer(nil)
	buf.Grow(512)
	buf.WriteRune('{')
	writeSplitRune := false
	for _, key := range keys {
		fv := v.V[key]
		vb, ok, err := fv.Placing(key)
		if err != nil {
			return nil, false, err
		}
		if !ok {
			continue
		}
		if writeSplitRune {
			buf.WriteRune(',')
		} else {
			writeSplitRune = true
		}
		buf.WriteString(`"` + key + `"`)
		buf.WriteRune(':')
		buf.Write(vb)
	}
	buf.WriteRune('}')

	return buf.Bytes(), true, nil
}

func (v *FieldValue) Placing(key string) ([]byte, bool, error) {

	if v == nil || v.GetKind() == nil {
		return []byte("null"), true, nil
	}

	cv, ok := v.GetCValue()
	if !ok || cv == nil {
		// 未找出的类型，直接返回null。
		return []byte("null"), true, nil
	}

	return cv.Placing(key)
}

type Placing interface {
	Placing(key string) ([]byte, bool, error)
}

func (v FieldValue_Bool) Placing(key string) ([]byte, bool, error) {
	// 使用strconv.FormatBool保持高性能
	return []byte(strconv.FormatBool(v.Bool)), true, nil
}

func (v FieldValue_BoolArray) Placing(key string) ([]byte, bool, error) {
	if v.BoolArray == nil {
		return []byte("null"), true, nil
	}

	vb, err := json.Marshal(v.BoolArray.V)

	return vb, true, err
}

func (v FieldValue_Text) Placing(key string) ([]byte, bool, error) {
	vb, err := json.Marshal(v.Text)
	if err != nil {
		return nil, false, err
	}

	return vb, true, nil
}

func (v FieldValue_TextArray) Placing(key string) ([]byte, bool, error) {
	if v.TextArray == nil {
		return []byte("null"), true, nil
	}

	vb, err := json.Marshal(v.TextArray.V)

	return vb, true, err
}

func (v FieldValue_NumberInt) Placing(key string) ([]byte, bool, error) {
	// 使用strconv.FormatInt保持高性能
	return []byte(strconv.FormatInt(v.NumberInt, 10)), true, nil
}

func (v FieldValue_NumberIntArray) Placing(key string) ([]byte, bool, error) {
	if v.NumberIntArray == nil {
		return []byte("null"), true, nil
	}

	vb, err := json.Marshal(v.NumberIntArray.V)

	return vb, true, err
}

func (v FieldValue_NumberFloat) Placing(key string) ([]byte, bool, error) {
	// 使用strconv.FormatFloat避免科学计数法，保持高性能
	return []byte(strconv.FormatFloat(v.NumberFloat, 'f', -1, 64)), true, nil
}

func (v FieldValue_NumberFloatArray) Placing(key string) ([]byte, bool, error) {
	if v.NumberFloatArray == nil {
		return []byte("null"), true, nil
	}

	vb, err := json.Marshal(v.NumberFloatArray.V)

	return vb, true, err
}

func (v FieldValue_ContentSort) Placing(key string) ([]byte, bool, error) {
	if v.ContentSort == nil {
		return []byte("null"), true, nil
	}

	vb, err := json.Marshal(v.ContentSort)

	return vb, true, err
}

func (v *FieldValue_File) Placing(key string) ([]byte, bool, error) {
	if isPackInfoIsNull(key) && v.File.Url == "" && v.File.Size == 0 {
		// 默认返回null
		return []byte("null"), true, nil
	}

	m := map[string]any{
		"url":    v.File.Url,
		"size":   v.File.Size,
		"expire": v.File.Expire,
		"ext":    v.File.Ext,
	}

	vb, err := json.Marshal(m)

	return vb, true, err
}

func (v *File) Placing(key string) ([]byte, error) {
	if isPackInfoIsNull(key) && v.Url == "" && v.Size == 0 {
		// 默认返回null
		return []byte("null"), nil
	}

	m := map[string]any{
		"url":    v.Url,
		"size":   v.Size,
		"expire": v.Expire,
		"ext":    v.Ext,
	}

	vb, err := json.Marshal(m)

	return vb, err
}

func (v *FieldValue_Image) Placing(key string) ([]byte, bool, error) {
	m := map[string]any{
		"url":    v.Image.Url,
		"size":   v.Image.Size,
		"expire": v.Image.Expire,
		"width":  v.Image.Width,
		"height": v.Image.Height,
		"ext":    v.Image.Ext,
	}

	vb, err := json.Marshal(m)

	return vb, true, err
}

func (v *FieldValue_Video) Placing(key string) ([]byte, bool, error) {
	m := map[string]any{
		"url":    v.Video.Url,
		"size":   v.Video.Size,
		"expire": v.Video.Expire,
		"width":  v.Video.Width,
		"height": v.Video.Height,
		"ext":    v.Video.Ext,
		"screenshot": map[string]any{
			"url":    "",
			"size":   0,
			"expire": 0,
			"width":  0,
			"height": 0,
			"ext":    "",
		},
	}

	if v.Video.Screenshot != nil {
		ss := map[string]any{
			"url":    v.Video.Screenshot.Url,
			"size":   v.Video.Screenshot.Size,
			"expire": v.Video.Screenshot.Expire,
			"width":  v.Video.Screenshot.Width,
			"height": v.Video.Screenshot.Height,
			"ext":    v.Video.Screenshot.Ext,
		}

		m["screenshot"] = ss
	}

	vb, err := json.Marshal(m)

	return vb, true, err
}

func (v *FieldValue_Reference) Placing(key string) ([]byte, bool, error) {
	// 不参与下发
	return nil, false, nil
}

func (v *FieldValue_Version) Placing(key string) ([]byte, bool, error) {
	// 不参与下发
	return nil, false, nil
}

// Placing 打包类型数据
func (v *FieldValue_PackInfo) Placing(key string) ([]byte, bool, error) {
	if v.PackInfo == nil {
		return []byte("null"), true, nil
	}

	buf := bytes.NewBuffer(nil)
	buf.Grow(512)
	buf.WriteRune('{')

	var (
		vb  []byte
		err error
	)
	if v.PackInfo.GetPackInfo() == nil {
		vb = []byte("null")
	} else {
		vb, err = v.PackInfo.GetPackInfo().Placing(packInfoField)
		if err != nil {
			return nil, false, err
		}
	}

	buf.WriteString(`"` + packInfoField + `":`)
	buf.Write(vb)
	buf.WriteRune(',')

	buf.WriteString(`"items":[`)
	writeSplitRune := false

	for _, item := range v.PackInfo.GetItems() {
		if item == nil {
			continue
		}
		vb, ok, err := item.Placing("")
		if err != nil {
			return nil, ok, err
		}
		if !ok {
			continue
		}
		if writeSplitRune {
			buf.WriteRune(',')
		} else {
			writeSplitRune = true
		}
		buf.Write(vb)
	}
	buf.WriteRune(']')
	buf.WriteRune('}')

	return buf.Bytes(), true, nil
}

func (v *FieldValue_GotoLink) Placing(key string) ([]byte, bool, error) {
	m := map[string]string{}
	for _, url := range v.GotoLink.GetUrls() {
		m[strings.ToLower(url.Client)] = url.Url
	}

	vb, err := json.Marshal(m)
	if err != nil {
		return nil, false, err
	}

	return vb, true, nil
}
func (v *FieldValue_Period) Placing(key string) ([]byte, bool, error) {
	return []byte(fmt.Sprintf(`{"begin":%d,"end":%d}`, v.Period.Begin, v.Period.End)), true, nil
}

func (v *FieldValue_ClientLocale) Placing(key string) ([]byte, bool, error) {
	// 不参与下发
	return nil, false, nil
}

func (v *FieldValue_ContentSource) Placing(key string) ([]byte, bool, error) {
	vb, err := json.Marshal(v.ContentSource.GetV())
	if err != nil {
		return nil, false, err
	}

	return vb, true, nil
}

// FieldValuesArray
func (v *FieldValue_FieldValues) Placing(key string) ([]byte, bool, error) {
	ret := []*MFieldValue{}
	if len(v.FieldValues.GetV()) > 0 {
		ret = v.FieldValues.GetV()
	}
	vb, err := json.Marshal(ret)
	if err != nil {
		return nil, false, err
	}

	return vb, true, nil
}

func (v *FieldValue_Price) Placing(key string) ([]byte, bool, error) {
	// 价格最终需转成简单类型，这里不参与下发，需要在组下发数据时根据条件进行过滤和转换
	return nil, false, nil
}

// RecommendSystem
func (v *FieldValue_RecommendSystem) Placing(key string) ([]byte, bool, error) {
	return nil, false, nil
}

// GradientContentSource
func (v *FieldValue_GradientContentSource) Placing(key string) ([]byte, bool, error) {
	return nil, false, nil
}
