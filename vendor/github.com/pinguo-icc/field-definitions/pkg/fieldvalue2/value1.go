package fieldvalue2

import (
	"encoding/json"

	"go.mongodb.org/mongo-driver/bson"
)

// UnmarshalBSON implements custom BSON unmarshaling for FieldValue, omitting Kind.
func (fv *FieldValue) UnmarshalBSON_1(data []byte) error {
	var m map[string]any
	if err := bson.Unmarshal(data, &m); err != nil {
		return err
	}

	// 还原 Kind
	if v, ok := m[fNameBool]; ok {
		if b, ok := v.(bool); ok {
			fv.Kind = &FieldValue_Bool{Bool: b}
			return nil
		}
	}
	if v, ok := m[fNameBoolArray]; ok {
		if arr, ok := v.([]any); ok {
			ba := &BoolArray{}
			for _, item := range arr {
				if b, ok := item.(bool); ok {
					ba.V = append(ba.V, b)
				}
			}
			fv.Kind = &FieldValue_BoolArray{BoolArray: ba}
			return nil
		}
	}
	if v, ok := m[fNameText]; ok {
		if s, ok := v.(string); ok {
			fv.Kind = &FieldValue_Text{Text: s}
			return nil
		}
	}
	if v, ok := m[fNameTextArray]; ok {
		if arr, ok := v.([]any); ok {
			ta := &TextArray{}
			for _, item := range arr {
				if s, ok := item.(string); ok {
					ta.V = append(ta.V, s)
				}
			}
			fv.Kind = &FieldValue_TextArray{TextArray: ta}
			return nil
		}
	}
	if v, ok := m[fNameNumberInt]; ok {
		if n, ok := v.(int64); ok {
			fv.Kind = &FieldValue_NumberInt{NumberInt: n}
			return nil
		}
		if n, ok := v.(float64); ok {
			fv.Kind = &FieldValue_NumberInt{NumberInt: int64(n)}
			return nil
		}
	}
	if v, ok := m[fNameNumberIntArray]; ok {
		if arr, ok := v.([]any); ok {
			nia := &NumberIntArray{}
			for _, item := range arr {
				if n, ok := item.(int64); ok {
					nia.V = append(nia.V, n)
				} else if n, ok := item.(float64); ok {
					nia.V = append(nia.V, int64(n))
				}
			}
			fv.Kind = &FieldValue_NumberIntArray{NumberIntArray: nia}
			return nil
		}
	}
	if v, ok := m[fNameNumberFloat]; ok {
		if f, ok := v.(float64); ok {
			fv.Kind = &FieldValue_NumberFloat{NumberFloat: f}
			return nil
		}
	}
	if v, ok := m[fNameNumberFloatArray]; ok {
		if arr, ok := v.([]any); ok {
			nfa := &NumberFloatArray{}
			for _, item := range arr {
				if f, ok := item.(float64); ok {
					nfa.V = append(nfa.V, f)
				}
			}
			fv.Kind = &FieldValue_NumberFloatArray{NumberFloatArray: nfa}
			return nil
		}
	}
	if v, ok := m[fNameFile]; ok {
		b, _ := bson.Marshal(v)
		var file File
		if err := bson.Unmarshal(b, &file); err == nil {
			fv.Kind = &FieldValue_File{File: &file}
			return nil
		}
	}
	if v, ok := m[fNameImage]; ok {
		b, _ := bson.Marshal(v)
		var image Image
		if err := bson.Unmarshal(b, &image); err == nil {
			fv.Kind = &FieldValue_Image{Image: &image}
			return nil
		}
	}
	if v, ok := m[fNameVideo]; ok {
		b, _ := bson.Marshal(v)
		var video Video
		if err := bson.Unmarshal(b, &video); err == nil {
			fv.Kind = &FieldValue_Video{Video: &video}
			return nil
		}
	}
	if v, ok := m[fNameReference]; ok {
		b, _ := bson.Marshal(v)
		var ref Reference
		if err := bson.Unmarshal(b, &ref); err == nil {
			fv.Kind = &FieldValue_Reference{Reference: &ref}
			return nil
		}
	}
	if v, ok := m[fNameVersion]; ok {
		b, _ := bson.Marshal(v)
		var ver Version
		if err := bson.Unmarshal(b, &ver); err == nil {
			fv.Kind = &FieldValue_Version{Version: &ver}
			return nil
		}
	}
	if v, ok := m[fNamePackInfo]; ok {
		b, _ := bson.Marshal(v)
		var pi PackInfo
		if err := bson.Unmarshal(b, &pi); err == nil {
			fv.Kind = &FieldValue_PackInfo{PackInfo: &pi}
			return nil
		}
	}
	if v, ok := m[fNameGotoLink]; ok {
		b, _ := bson.Marshal(v)
		var gl GotoLink
		if err := bson.Unmarshal(b, &gl); err == nil {
			fv.Kind = &FieldValue_GotoLink{GotoLink: &gl}
			return nil
		}
	}
	if v, ok := m[fNamePeriod]; ok {
		b, _ := bson.Marshal(v)
		var p Period
		if err := bson.Unmarshal(b, &p); err == nil {
			fv.Kind = &FieldValue_Period{Period: &p}
			return nil
		}
	}
	if v, ok := m[fNameClientLocale]; ok {
		b, _ := bson.Marshal(v)
		var cl ClientLocale
		if err := bson.Unmarshal(b, &cl); err == nil {
			fv.Kind = &FieldValue_ClientLocale{ClientLocale: &cl}
			return nil
		}
	}
	if v, ok := m[fNameFieldValues]; ok {
		b, _ := bson.Marshal(v)
		var fva FieldValuesArray
		if err := bson.Unmarshal(b, &fva); err == nil {
			fv.Kind = &FieldValue_FieldValues{FieldValues: &fva}
			return nil
		}
	}
	if v, ok := m[fNameContentSort]; ok {
		b, _ := bson.Marshal(v)
		var cs ContentSort
		if err := bson.Unmarshal(b, &cs); err == nil {
			fv.Kind = &FieldValue_ContentSort{ContentSort: &cs}
			return nil
		}
	}
	if v, ok := m[fNameContentSource]; ok {
		b, _ := bson.Marshal(v)
		var csa ContentSourceWithRuleArray
		if err := bson.Unmarshal(b, &csa); err == nil {
			fv.Kind = &FieldValue_ContentSource{ContentSource: &csa}
			return nil
		}
	}
	if v, ok := m[fNameMFieldValue]; ok {
		b, _ := bson.Marshal(v)
		var mf MFieldValue
		if err := bson.Unmarshal(b, &mf); err == nil {
			fv.Kind = &FieldValue_MFieldValue{MFieldValue: &mf}
			return nil
		}
	}
	if v, ok := m[fNamePrice]; ok {
		b, _ := bson.Marshal(v)
		var pa PriceArray
		if err := bson.Unmarshal(b, &pa); err == nil {
			fv.Kind = &FieldValue_Price{Price: &pa}
			return nil
		}
	}
	if v, ok := m[fNameRecommendSystem]; ok {
		b, _ := bson.Marshal(v)
		var rs RecommendSystem
		if err := bson.Unmarshal(b, &rs); err == nil {
			fv.Kind = &FieldValue_RecommendSystem{RecommendSystem: &rs}
			return nil
		}
	}
	if v, ok := m[fNameGradientContentSource]; ok {
		b, _ := bson.Marshal(v)
		var gcs GradientContentSource
		if err := bson.Unmarshal(b, &gcs); err == nil {
			fv.Kind = &FieldValue_GradientContentSource{GradientContentSource: &gcs}
			return nil
		}
	}
	// 未识别到类型，Kind 置为 nil
	fv.Kind = nil
	return nil
}

// UnmarshalJSON implements custom JSON unmarshaling for FieldValue，支持直接字段值反序列化到 Kind。
func (fv *FieldValue) UnmarshalJSON_1(data []byte) error {
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		// 只允许对象类型
		return err
	}

	if v, ok := m[fNameBool]; ok {
		if b, ok := v.(bool); ok {
			fv.Kind = &FieldValue_Bool{Bool: b}
			return nil
		}
	}
	if v, ok := m[fNameBoolArray]; ok {
		if arr, ok := v.([]any); ok {
			ba := &BoolArray{}
			for _, item := range arr {
				if b, ok := item.(bool); ok {
					ba.V = append(ba.V, b)
				}
			}
			fv.Kind = &FieldValue_BoolArray{BoolArray: ba}
			return nil
		}
	}
	if v, ok := m[fNameText]; ok {
		if s, ok := v.(string); ok {
			fv.Kind = &FieldValue_Text{Text: s}
			return nil
		}
	}
	if v, ok := m[fNameTextArray]; ok {
		if arr, ok := v.([]any); ok {
			ta := &TextArray{}
			for _, item := range arr {
				if s, ok := item.(string); ok {
					ta.V = append(ta.V, s)
				}
			}
			fv.Kind = &FieldValue_TextArray{TextArray: ta}
			return nil
		}
	}
	if v, ok := m[fNameNumberInt]; ok {
		if n, ok := v.(int64); ok {
			fv.Kind = &FieldValue_NumberInt{NumberInt: n}
			return nil
		}
		if n, ok := v.(float64); ok {
			fv.Kind = &FieldValue_NumberInt{NumberInt: int64(n)}
			return nil
		}
	}
	if v, ok := m[fNameNumberIntArray]; ok {
		if arr, ok := v.([]any); ok {
			nia := &NumberIntArray{}
			for _, item := range arr {
				if n, ok := item.(int64); ok {
					nia.V = append(nia.V, n)
				} else if n, ok := item.(float64); ok {
					nia.V = append(nia.V, int64(n))
				}
			}
			fv.Kind = &FieldValue_NumberIntArray{NumberIntArray: nia}
			return nil
		}
	}
	if v, ok := m[fNameNumberFloat]; ok {
		if f, ok := v.(float64); ok {
			fv.Kind = &FieldValue_NumberFloat{NumberFloat: f}
			return nil
		}
	}
	if v, ok := m[fNameNumberFloatArray]; ok {
		if arr, ok := v.([]any); ok {
			nfa := &NumberFloatArray{}
			for _, item := range arr {
				if f, ok := item.(float64); ok {
					nfa.V = append(nfa.V, f)
				}
			}
			fv.Kind = &FieldValue_NumberFloatArray{NumberFloatArray: nfa}
			return nil
		}
	}
	if v, ok := m[fNameFile]; ok {
		b, _ := json.Marshal(v)
		var file File
		if err := json.Unmarshal(b, &file); err == nil {
			fv.Kind = &FieldValue_File{File: &file}
			return nil
		}
	}
	if v, ok := m[fNameImage]; ok {
		b, _ := json.Marshal(v)
		var image Image
		if err := json.Unmarshal(b, &image); err == nil {
			fv.Kind = &FieldValue_Image{Image: &image}
			return nil
		}
	}
	if v, ok := m[fNameVideo]; ok {
		b, _ := json.Marshal(v)
		var video Video
		if err := json.Unmarshal(b, &video); err == nil {
			fv.Kind = &FieldValue_Video{Video: &video}
			return nil
		}
	}
	if v, ok := m[fNameReference]; ok {
		b, _ := json.Marshal(v)
		var ref Reference
		if err := json.Unmarshal(b, &ref); err == nil {
			fv.Kind = &FieldValue_Reference{Reference: &ref}
			return nil
		}
	}
	if v, ok := m[fNameVersion]; ok {
		b, _ := json.Marshal(v)
		var ver Version
		if err := json.Unmarshal(b, &ver); err == nil {
			fv.Kind = &FieldValue_Version{Version: &ver}
			return nil
		}
	}
	if v, ok := m[fNamePackInfo]; ok {
		b, _ := json.Marshal(v)
		var pi PackInfo
		if err := json.Unmarshal(b, &pi); err == nil {
			fv.Kind = &FieldValue_PackInfo{PackInfo: &pi}
			return nil
		}
	}
	if v, ok := m[fNameGotoLink]; ok {
		b, _ := json.Marshal(v)
		var gl GotoLink
		if err := json.Unmarshal(b, &gl); err == nil {
			fv.Kind = &FieldValue_GotoLink{GotoLink: &gl}
			return nil
		}
	}
	if v, ok := m[fNamePeriod]; ok {
		b, _ := json.Marshal(v)
		var p Period
		if err := json.Unmarshal(b, &p); err == nil {
			fv.Kind = &FieldValue_Period{Period: &p}
			return nil
		}
	}
	if v, ok := m[fNameClientLocale]; ok {
		b, _ := json.Marshal(v)
		var cl ClientLocale
		if err := json.Unmarshal(b, &cl); err == nil {
			fv.Kind = &FieldValue_ClientLocale{ClientLocale: &cl}
			return nil
		}
	}
	if v, ok := m[fNameFieldValues]; ok {
		b, _ := json.Marshal(v)
		var fva FieldValuesArray
		if err := json.Unmarshal(b, &fva); err == nil {
			fv.Kind = &FieldValue_FieldValues{FieldValues: &fva}
			return nil
		}
	}
	if v, ok := m[fNameContentSort]; ok {
		b, _ := json.Marshal(v)
		var cs ContentSort
		if err := json.Unmarshal(b, &cs); err == nil {
			fv.Kind = &FieldValue_ContentSort{ContentSort: &cs}
			return nil
		}
	}
	if v, ok := m[fNameContentSource]; ok {
		b, _ := json.Marshal(v)
		var csa ContentSourceWithRuleArray
		if err := json.Unmarshal(b, &csa); err == nil {
			fv.Kind = &FieldValue_ContentSource{ContentSource: &csa}
			return nil
		}
	}
	if v, ok := m[fNameMFieldValue]; ok {
		b, _ := json.Marshal(v)
		var mf MFieldValue
		if err := json.Unmarshal(b, &mf); err == nil {
			fv.Kind = &FieldValue_MFieldValue{MFieldValue: &mf}
			return nil
		}
	}
	if v, ok := m[fNamePrice]; ok {
		b, _ := json.Marshal(v)
		var pa PriceArray
		if err := json.Unmarshal(b, &pa); err == nil {
			fv.Kind = &FieldValue_Price{Price: &pa}
			return nil
		}
	}
	if v, ok := m[fNameRecommendSystem]; ok {
		b, _ := json.Marshal(v)
		var rs RecommendSystem
		if err := json.Unmarshal(b, &rs); err == nil {
			fv.Kind = &FieldValue_RecommendSystem{RecommendSystem: &rs}
			return nil
		}
	}
	if v, ok := m[fNameGradientContentSource]; ok {
		b, _ := json.Marshal(v)
		var gcs GradientContentSource
		if err := json.Unmarshal(b, &gcs); err == nil {
			fv.Kind = &FieldValue_GradientContentSource{GradientContentSource: &gcs}
			return nil
		}
	}
	// 未识别到类型，Kind 置为 nil
	fv.Kind = nil
	return nil
}
