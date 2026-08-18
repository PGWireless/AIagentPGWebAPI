package fieldvalue

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func (x *Period) MarshalJSON() ([]byte, error) {
	type period struct {
		Begin int64 `json:"begin"`
		End   int64 `json:"end"`
	}

	return json.Marshal(&period{x.Begin, x.End})
}

// FieldValues 重写序列化
func (v *FieldValues) MarshalJSON() ([]byte, error) {
	vb, _, err := v.Placing()
	if err != nil {
		return nil, err
	}

	return vb, nil
}

func (v *FieldValues) Placing() ([]byte, bool, error) {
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
		vb, ok, err := fv.Placing()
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

func (v *FieldValue) Placing() ([]byte, bool, error) {
	nullvb, err := json.Marshal(nil)
	if err != nil {
		return nil, false, err
	}
	if v == nil {
		return nullvb, true, nil
	}
	if v.Bool != nil {
		vb, err := json.Marshal(v.GetBool())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}
	if v.BoolArray != nil {
		vb, err := json.Marshal(v.GetBoolArray())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}
	if v.Text != nil {
		vb, err := json.Marshal(v.GetText())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}

	if v.TextArray != nil {
		vb, err := json.Marshal(v.GetTextArray())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}

	if v.NumberInt != nil {
		vb, err := json.Marshal(v.GetNumberInt())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}

	if v.NumberIntArray != nil {
		vb, err := json.Marshal(v.GetNumberIntArray())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}

	if v.NumberFloat != nil {
		vb, err := json.Marshal(v.GetNumberFloat())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}

	if v.NumberFloatArray != nil {
		vb, err := json.Marshal(v.GetNumberFloatArray())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}
	if v.ContentSort != nil {
		vb, err := json.Marshal(v.GetContentSort())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}
	if v.File != nil {
		return v.File.Placing()
	}
	if v.Image != nil {
		return v.Image.Placing()
	}
	if v.Video != nil {
		return v.Video.Placing()
	}
	if v.Reference != nil {
		return v.Reference.Placing()
	}
	if v.Version != nil {
		return v.Version.Placing()
	}
	if v.PackInfo != nil {
		return v.PackInfo.Placing()
	}
	if v.GotoLink != nil {
		return v.GotoLink.Placing()
	}
	if v.Period != nil {
		return v.Period.Placing()
	}
	if v.ClientLocale != nil {
		return v.ClientLocale.Placing()
	}
	if v.FieldValues != nil {
		vb, err := json.Marshal(v.FieldValues)
		if err != nil {
			return nil, false, err
		}

		return vb, true, err
	}

	if v.ContentSource != nil {
		vb, err := json.Marshal(v.GetContentSource())
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	}

	if v.MFieldValue != nil {
		return v.MFieldValue.Placing()
	}

	// 价格最终需转成简单类型，这里不参与下发，需要在组下发数据时根据条件进行过滤和转换
	if len(v.Price) != 0 {
		return nil, false, nil
	}

	return v.defaultValuePlacing()
}

func (fv *FieldValue) defaultValuePlacing() ([]byte, bool, error) {
	nullvb, err := json.Marshal(nil)
	if err != nil {
		return nil, false, err
	}
	if fv == nil {
		return nullvb, true, nil
	}
	switch fv.Type {
	case 18:
		vb, err := json.Marshal([]*FieldValues{})
		if err != nil {
			return nil, false, err
		}

		return vb, true, nil
	default:
		return nullvb, true, nil
	}
}

type Placing interface {
	Placing() ([]byte, bool, error)
}

func (v *File) Placing() ([]byte, bool, error) {
	m := map[string]any{
		"url":    v.Url,
		"size":   v.Size,
		"expire": v.Expire,
		"ext":    v.Ext,
	}
	vb, err := json.Marshal(m)
	if err != nil {
		return nil, false, err
	}

	return vb, true, nil
}

func (v *Image) Placing() ([]byte, bool, error) {
	m := map[string]any{
		"url":    v.Url,
		"size":   v.Size,
		"expire": v.Expire,
		"width":  v.Width,
		"height": v.Height,
		"ext":    v.Ext,
	}

	vb, err := json.Marshal(m)
	if err != nil {
		return nil, false, err
	}

	return vb, true, nil
}

func (v *Video) Placing() ([]byte, bool, error) {
	m := map[string]any{
		"url":    v.Url,
		"size":   v.Size,
		"expire": v.Expire,
		"width":  v.Width,
		"height": v.Height,
		"ext":    v.Ext,
		"screenshot": map[string]any{
			"url":    "",
			"size":   0,
			"expire": 0,
			"width":  0,
			"height": 0,
			"ext":    "",
		},
	}

	if v.Screenshot != nil {
		ss := map[string]any{
			"url":    v.Screenshot.Url,
			"size":   v.Screenshot.Size,
			"expire": v.Screenshot.Expire,
			"width":  v.Screenshot.Width,
			"height": v.Screenshot.Height,
			"ext":    v.Screenshot.Ext,
		}

		m["screenshot"] = ss
	}

	vb, err := json.Marshal(m)
	if err != nil {
		return nil, false, err
	}

	return vb, true, nil
}

func (v *Reference) Placing() ([]byte, bool, error) {
	// 不参与下发
	return nil, false, nil
}

func (v *Version) Placing() ([]byte, bool, error) {
	// 不参与下发
	return nil, false, nil
}

func (v *PackInfo) Placing() ([]byte, bool, error) {
	buf := bytes.NewBuffer(nil)
	buf.Grow(512)
	buf.WriteRune('{')

	var (
		vb  []byte
		err error
	)
	if v.PackInfo == nil {
		vb, err = json.Marshal(nil)
		if err != nil {
			return nil, false, err
		}
	} else {
		vb, _, err = v.PackInfo.Placing()
		if err != nil {
			return nil, false, err
		}
	}

	buf.WriteString(`"packInfo":`)
	buf.Write(vb)
	buf.WriteRune(',')

	buf.WriteString(`"items":[`)
	writeSplitRune := false
	for _, item := range v.Items {
		if item == nil {
			continue
		}
		vb, ok, err := item.Placing()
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

func (v *GotoLink) Placing() ([]byte, bool, error) {
	m := map[string]string{}
	for _, url := range v.Urls {
		m[strings.ToLower(url.Client)] = url.Url
	}

	vb, err := json.Marshal(m)
	if err != nil {
		return nil, false, err
	}

	return vb, true, nil
}
func (v *Period) Placing() ([]byte, bool, error) {
	return []byte(fmt.Sprintf(`{"begin":%d,"end":%d}`, v.Begin, v.End)), true, nil
}

func (v *ClientLocale) Placing() ([]byte, bool, error) {
	// 不参与下发
	return nil, false, nil
}

func (v *ContentSource) Placing() ([]byte, bool, error) {
	vb, err := json.Marshal(v)
	if err != nil {
		return nil, false, err
	}

	return vb, true, nil
}
