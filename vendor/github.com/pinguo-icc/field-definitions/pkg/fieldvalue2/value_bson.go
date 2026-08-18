package fieldvalue2

import (
	"go.mongodb.org/mongo-driver/bson"
)

// 提取 BSON 字段名（假设单字段对象）
func bsonFieldName(data []byte) (string, bool) {
	if len(data) < 6 {
		return "", false
	}
	// 跳过4字节长度和1字节类型
	start := 5
	end := start
	for end < len(data) && data[end] != 0 {
		end++
	}
	if end >= len(data) {
		return "", false
	}
	return string(data[start:end]), true
}

func (mfv *MFieldValue) MarshalBSON() ([]byte, error) {
	return bson.Marshal(mfv.V)
}

// MarshalBSON implements custom BSON marshaling for FieldValue, omitting Kind.
func (fv *FieldValue) MarshalBSON() ([]byte, error) {
	if fv == nil {
		return []byte("null"), nil
	}

	m := make(map[string]interface{})
	switch v := fv.Kind.(type) {
	case *FieldValue_Bool:
		m[fNameBool] = v.Bool
	case *FieldValue_BoolArray:
		if v.BoolArray != nil {
			m[fNameBoolArray] = v.BoolArray.GetV()
		}
	case *FieldValue_Text:
		m[fNameText] = v.Text
	case *FieldValue_TextArray:
		if v.TextArray != nil {
			m[fNameTextArray] = v.TextArray.GetV()
		}
	case *FieldValue_NumberInt:
		m[fNameNumberInt] = v.NumberInt
	case *FieldValue_NumberIntArray:
		if v.NumberIntArray != nil {
			m[fNameNumberIntArray] = v.NumberIntArray.GetV()
		}
	case *FieldValue_NumberFloat:
		m[fNameNumberFloat] = v.NumberFloat
	case *FieldValue_NumberFloatArray:
		if v.NumberFloatArray != nil {
			m[fNameNumberFloatArray] = v.NumberFloatArray.GetV()
		}
	case *FieldValue_File:
		m[fNameFile] = v.File
	case *FieldValue_Image:
		m[fNameImage] = v.Image
	case *FieldValue_Video:
		m[fNameVideo] = v.Video
	case *FieldValue_Reference:
		m[fNameReference] = v.Reference
	case *FieldValue_Version:
		if v.Version != nil {
			m[fNameVersion] = v.Version.GetV()
		}
	case *FieldValue_PackInfo:
		m[fNamePackInfo] = v.PackInfo
	case *FieldValue_GotoLink:
		m[fNameGotoLink] = v.GotoLink
	case *FieldValue_Period:
		m[fNamePeriod] = v.Period
	case *FieldValue_ClientLocale:
		m[fNameClientLocale] = v.ClientLocale
	case *FieldValue_FieldValues:
		if v.FieldValues != nil {
			m[fNameFieldValues] = v.FieldValues.GetV()
		}
	case *FieldValue_ContentSort:
		m[fNameContentSort] = v.ContentSort
	case *FieldValue_ContentSource:
		if v.ContentSource != nil {
			m[fNameContentSource] = v.ContentSource.GetV()
		}
	case *FieldValue_MFieldValue:
		if v.MFieldValue != nil {
			m[fNameMFieldValue] = v.MFieldValue.GetV()
		}
	case *FieldValue_Price:
		if v.Price != nil {
			m[fNamePrice] = v.Price.GetV()
		}
	case *FieldValue_RecommendSystem:
		m[fNameRecommendSystem] = v.RecommendSystem
	case *FieldValue_GradientContentSource:
		m[fNameGradientContentSource] = v.GradientContentSource
	}
	return bson.Marshal(m)
}

func (mfv *MFieldValue) UnmarshalBSON(data []byte) error {
	tmp := make(map[string]*FieldValue, 0)
	if err := bson.Unmarshal(data, &tmp); err == nil {
		mfv.V = tmp
		return nil
	}

	return nil
}

// UnmarshalBSON implements custom BSON unmarshaling for FieldValue, omitting Kind.
func (fv *FieldValue) UnmarshalBSON(data []byte) error {
	fv.Kind = nil
	name, ok := bsonFieldName(data)
	if !ok {
		return nil
	}
	switch name {
	case fNameBool:
		tmp := &FieldValue_Bool{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameBoolArray:
		tmp := make(map[string][]bool, 0)
		if err := bson.Unmarshal(data, &tmp); err == nil {
			fv.Kind = &FieldValue_BoolArray{BoolArray: &BoolArray{V: tmp[fNameBoolArray]}}
			return nil
		}
	case fNameText:
		tmp := &FieldValue_Text{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameTextArray:
		tmp := make(map[string][]string, 0)
		if err := bson.Unmarshal(data, &tmp); err == nil {
			fv.Kind = &FieldValue_TextArray{TextArray: &TextArray{V: tmp[fNameTextArray]}}
			return nil
		}
	case fNameNumberInt:
		tmp := &FieldValue_NumberInt{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameNumberIntArray:
		tmp := make(map[string][]int64, 0)
		if err := bson.Unmarshal(data, &tmp); err == nil {
			fv.Kind = &FieldValue_NumberIntArray{NumberIntArray: &NumberIntArray{V: tmp[fNameNumberIntArray]}}
			return nil
		}
	case fNameNumberFloat:
		tmp := &FieldValue_NumberFloat{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameNumberFloatArray:
		tmp := make(map[string][]float64, 0)
		if err := bson.Unmarshal(data, &tmp); err == nil {
			fv.Kind = &FieldValue_NumberFloatArray{NumberFloatArray: &NumberFloatArray{V: tmp[fNameNumberFloatArray]}}
			return nil
		}
	case fNameFile:
		tmp := &FieldValue_File{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameImage:
		tmp := &FieldValue_Image{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameVideo:
		tmp := &FieldValue_Video{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameReference:
		tmp := &FieldValue_Reference{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameVersion:
		tmp := make(map[string]map[string]*ClientVersion, 0)
		if err := bson.Unmarshal(data, &tmp); err == nil {
			fv.Kind = &FieldValue_Version{Version: &Version{V: tmp[fNameVersion]}}
			return nil
		}
	case fNamePackInfo:
		tmp := &FieldValue_PackInfo{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameGotoLink:
		tmp := &FieldValue_GotoLink{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNamePeriod:
		tmp := &FieldValue_Period{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameClientLocale:
		tmp := &FieldValue_ClientLocale{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameFieldValues:
		tmp := make(map[string][]*MFieldValue, 0)
		if err := bson.Unmarshal(data, &tmp); err == nil {
			fv.Kind = &FieldValue_FieldValues{FieldValues: &FieldValuesArray{V: tmp[fNameFieldValues]}}
			return nil
		}
	case fNameContentSort:
		tmp := &FieldValue_ContentSort{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameContentSource:
		tmp := make(map[string][]*ContentSourceWithRule, 0)
		if err := bson.Unmarshal(data, &tmp); err == nil {
			fv.Kind = &FieldValue_ContentSource{ContentSource: &ContentSourceWithRuleArray{V: tmp[fNameContentSource]}}
			return nil
		}
	case fNameMFieldValue:
		tmp := make(map[string]map[string]*FieldValue, 0)
		if err := bson.Unmarshal(data, &tmp); err == nil {
			fv.Kind = &FieldValue_MFieldValue{MFieldValue: &MFieldValue{V: tmp[fNameMFieldValue]}}
			return nil
		}
	case fNamePrice:
		tmp := make(map[string][]*Price, 0)
		if err := bson.Unmarshal(data, &tmp); err == nil {
			fv.Kind = &FieldValue_Price{Price: &PriceArray{V: tmp[fNamePrice]}}
			return nil
		}
	case fNameRecommendSystem:
		tmp := &FieldValue_RecommendSystem{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	case fNameGradientContentSource:
		tmp := &FieldValue_GradientContentSource{}
		if err := bson.Unmarshal(data, tmp); err == nil {
			fv.Kind = tmp
			return nil
		}
	}

	return nil
}
