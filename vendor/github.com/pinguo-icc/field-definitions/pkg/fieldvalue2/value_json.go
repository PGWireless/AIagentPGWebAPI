package fieldvalue2

// 提取 JSON 字段名（假设单字段对象）
func (fv *FieldValue) jsonFieldName(data []byte) (string, bool) {
	lData := len(data)
	if lData < 2 {
		return "", false
	}
	max := lData - 1

	start := 0
	end := 0
	for i := 0; i < max; i++ {
		if data[i] == '"' {
			if start == 0 {
				start = i + 1
			} else {
				end = i
				break
			}
		}
	}
	if start == 0 || end == 0 {
		return "", false
	}

	return string(data[start:end]), true
}

// MarshalJSON implements custom JSON marshaling for FieldValue, omitting Kind 层级，直接输出字段值。
// func (fv *FieldValue) MarshalJSON() ([]byte, error) {
// 	if fv == nil {
// 		return []byte("null"), nil
// 	}
// 	var m any
// 	switch v := fv.Kind.(type) {
// 	case *FieldValue_Bool:
// 		m = v.Bool
// 	case *FieldValue_BoolArray:
// 		if v.BoolArray != nil {
// 			m = v.BoolArray.V
// 		}
// 	case *FieldValue_Text:
// 		m = v.Text
// 	case *FieldValue_TextArray:
// 		if v.TextArray != nil {
// 			m = v.TextArray.V
// 		}
// 	case *FieldValue_NumberInt:
// 		m = v.NumberInt
// 	case *FieldValue_NumberIntArray:
// 		if v.NumberIntArray != nil {
// 			m = v.NumberIntArray.V
// 		}
// 	case *FieldValue_NumberFloat:
// 		m = v.NumberFloat
// 	case *FieldValue_NumberFloatArray:
// 		if v.NumberFloatArray != nil {
// 			m = v.NumberFloatArray.V
// 		}
// 	case *FieldValue_File:
// 		m = v.File
// 	case *FieldValue_Image:
// 		m = v.Image
// 	case *FieldValue_Video:
// 		m = v.Video
// 	case *FieldValue_Reference:
// 		m = v.Reference
// 	case *FieldValue_Version:
// 		m = v.Version
// 	case *FieldValue_PackInfo:
// 		m = v.PackInfo
// 	case *FieldValue_GotoLink:
// 		m = v.GotoLink
// 	case *FieldValue_Period:
// 		m = v.Period
// 	case *FieldValue_ClientLocale:
// 		m = v.ClientLocale
// 	case *FieldValue_FieldValues:
// 		m = v.FieldValues
// 	case *FieldValue_ContentSort:
// 		m = v.ContentSort
// 	case *FieldValue_ContentSource:
// 		m = v.ContentSource
// 	case *FieldValue_MFieldValue:
// 		m = v.MFieldValue
// 	case *FieldValue_Price:
// 		m = v.Price
// 	case *FieldValue_RecommendSystem:
// 		m = v.RecommendSystem
// 	case *FieldValue_GradientContentSource:
// 		m = v.GradientContentSource
// 	}
// 	return json.Marshal(m)
// }

// func (mfv *MFieldValue) UnmarshalJSON(data []byte) error {

// 	return nil
// }

// // UnmarshalJSON implements custom JSON unmarshaling for FieldValue，支持直接字段值反序列化到 Kind。
// func (fv *FieldValue) UnmarshalJSON(data []byte) error {
// 	fv.Kind = nil
// 	name, ok := fv.jsonFieldName(data)
// 	if !ok || name == "" {
// 		return nil
// 	}
// 	switch name {
// 	case fNameBool:
// 		tmp := &FieldValue_Bool{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameBoolArray:
// 		tmp := make(map[string][]bool, 0)
// 		if err := json.Unmarshal(data, &tmp); err == nil {
// 			fv.Kind = &FieldValue_BoolArray{BoolArray: &BoolArray{V: tmp[fNameBoolArray]}}
// 			return nil
// 		}
// 	case fNameText:
// 		tmp := &FieldValue_Text{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameTextArray:
// 		tmp := make(map[string][]string, 0)
// 		if err := json.Unmarshal(data, &tmp); err == nil {
// 			fv.Kind = &FieldValue_TextArray{TextArray: &TextArray{V: tmp[fNameTextArray]}}
// 			return nil
// 		}
// 	case fNameNumberInt:
// 		tmp := &FieldValue_NumberInt{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		} else {
// 			fmt.Println("err", err)
// 		}

// 	case fNameNumberIntArray:
// 		tmp := make(map[string][]int64, 0)
// 		if err := json.Unmarshal(data, &tmp); err == nil {
// 			fv.Kind = &FieldValue_NumberIntArray{NumberIntArray: &NumberIntArray{V: tmp[fNameNumberIntArray]}}
// 			return nil
// 		}
// 	case fNameNumberFloat:
// 		tmp := &FieldValue_NumberFloat{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameNumberFloatArray:
// 		tmp := make(map[string][]float64, 0)
// 		if err := json.Unmarshal(data, &tmp); err == nil {
// 			fv.Kind = &FieldValue_NumberFloatArray{NumberFloatArray: &NumberFloatArray{V: tmp[fNameNumberFloatArray]}}
// 			return nil
// 		}
// 	case fNameFile:
// 		tmp := &FieldValue_File{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameImage:
// 		tmp := &FieldValue_Image{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameVideo:
// 		tmp := &FieldValue_Video{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameReference:
// 		tmp := &FieldValue_Reference{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameVersion:
// 		tmp := make(map[string]map[string]*ClientVersion, 0)
// 		if err := json.Unmarshal(data, &tmp); err == nil {
// 			fv.Kind = &FieldValue_Version{Version: &Version{V: tmp[fNameVersion]}}
// 			return nil
// 		}
// 	case fNamePackInfo:
// 		tmp := &FieldValue_PackInfo{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameGotoLink:
// 		tmp := &FieldValue_GotoLink{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNamePeriod:
// 		tmp := &FieldValue_Period{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameClientLocale:
// 		tmp := &FieldValue_ClientLocale{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameFieldValues:
// 		tmp := make(map[string][]*MFieldValue, 0)
// 		if err := json.Unmarshal(data, &tmp); err == nil {
// 			fv.Kind = &FieldValue_FieldValues{FieldValues: &FieldValuesArray{V: tmp[fNameFieldValues]}}
// 			return nil
// 		}
// 	case fNameContentSort:
// 		tmp := &FieldValue_ContentSort{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameContentSource:
// 		tmp := make(map[string][]*ContentSourceWithRule, 0)
// 		if err := json.Unmarshal(data, &tmp); err == nil {
// 			fv.Kind = &FieldValue_ContentSource{ContentSource: &ContentSourceWithRuleArray{V: tmp[fNameContentSource]}}
// 			return nil
// 		}
// 	case fNameMFieldValue:
// 		tmp := make(map[string]map[string]*FieldValue, 0)
// 		if err := json.Unmarshal(data, &tmp); err == nil {
// 			fv.Kind = &FieldValue_MFieldValue{MFieldValue: &MFieldValue{V: tmp[fNameMFieldValue]}}
// 			return nil
// 		}
// 	case fNamePrice:
// 		tmp := make(map[string][]*Price, 0)
// 		if err := json.Unmarshal(data, &tmp); err == nil {
// 			fv.Kind = &FieldValue_Price{Price: &PriceArray{V: tmp[fNamePrice]}}
// 			return nil
// 		}
// 	case fNameRecommendSystem:
// 		tmp := &FieldValue_RecommendSystem{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	case fNameGradientContentSource:
// 		tmp := &FieldValue_GradientContentSource{}
// 		if err := json.Unmarshal(data, tmp); err == nil {
// 			fv.Kind = tmp
// 			return nil
// 		}
// 	}
// 	// 未识别到类型，Kind 置为 nil

// 	return errors.New("unsupported field value type")
// }
