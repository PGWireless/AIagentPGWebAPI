package fieldvalue2

func IsText(v *FieldValue) (string, bool) {
	if x, ok := v.GetKind().(*FieldValue_Text); ok {
		return x.Text, true
	}
	return "", false
}

// IsBool 检查是否为布尔类型
func IsBool(v *FieldValue) (bool, bool) {
	if x, ok := v.GetKind().(*FieldValue_Bool); ok {
		return x.Bool, true
	}
	return false, false
}

// IsBoolArray 检查是否为布尔数组类型
func IsBoolArray(v *FieldValue) ([]bool, bool) {
	if x, ok := v.GetKind().(*FieldValue_BoolArray); ok {
		if x.BoolArray != nil {
			return x.BoolArray.GetV(), true
		}
	}
	return nil, false
}

// IsTextArray 检查是否为文本数组类型
func IsTextArray(v *FieldValue) ([]string, bool) {
	if x, ok := v.GetKind().(*FieldValue_TextArray); ok {
		if x.TextArray != nil {
			return x.TextArray.GetV(), true
		}
	}
	return nil, false
}

// IsNumberInt 检查是否为整数类型
func IsNumberInt(v *FieldValue) (int64, bool) {
	if x, ok := v.GetKind().(*FieldValue_NumberInt); ok {
		return x.NumberInt, true
	}
	return 0, false
}

// IsNumberIntArray 检查是否为整数数组类型
func IsNumberIntArray(v *FieldValue) ([]int64, bool) {
	if x, ok := v.GetKind().(*FieldValue_NumberIntArray); ok {
		if x.NumberIntArray != nil {
			return x.NumberIntArray.GetV(), true
		}
	}
	return nil, false
}

// IsNumberFloat 检查是否为浮点数类型
func IsNumberFloat(v *FieldValue) (float64, bool) {
	if x, ok := v.GetKind().(*FieldValue_NumberFloat); ok {
		return x.NumberFloat, true
	}
	return 0, false
}

// IsNumberFloatArray 检查是否为浮点数数组类型
func IsNumberFloatArray(v *FieldValue) ([]float64, bool) {
	if x, ok := v.GetKind().(*FieldValue_NumberFloatArray); ok {
		if x.NumberFloatArray != nil {
			return x.NumberFloatArray.GetV(), true
		}
	}
	return nil, false
}

// IsFile 检查是否为文件类型
func IsFile(v *FieldValue) (*File, bool) {
	if x, ok := v.GetKind().(*FieldValue_File); ok {
		return x.File, true
	}
	return nil, false
}

// IsImage 检查是否为图片类型
func IsImage(v *FieldValue) (*Image, bool) {
	if x, ok := v.GetKind().(*FieldValue_Image); ok {
		return x.Image, true
	}
	return nil, false
}

// IsVideo 检查是否为视频类型
func IsVideo(v *FieldValue) (*Video, bool) {
	if x, ok := v.GetKind().(*FieldValue_Video); ok {
		return x.Video, true
	}
	return nil, false
}

// IsReference 检查是否为引用类型
func IsReference(v *FieldValue) (*Reference, bool) {
	if x, ok := v.GetKind().(*FieldValue_Reference); ok {
		return x.Reference, true
	}
	return nil, false
}

// IsVersion 检查是否为版本类型
func IsVersion(v *FieldValue) (*Version, bool) {
	if x, ok := v.GetKind().(*FieldValue_Version); ok {
		return x.Version, true
	}
	return nil, false
}

// IsPackInfo 检查是否为包信息类型
func IsPackInfo(v *FieldValue) (*PackInfo, bool) {
	if x, ok := v.GetKind().(*FieldValue_PackInfo); ok {
		return x.PackInfo, true
	}
	return nil, false
}

// IsGotoLink 检查是否为跳转链接类型
func IsGotoLink(v *FieldValue) (*GotoLink, bool) {
	if x, ok := v.GetKind().(*FieldValue_GotoLink); ok {
		return x.GotoLink, true
	}
	return nil, false
}

// IsPeriod 检查是否为时间段类型
func IsPeriod(v *FieldValue) (*Period, bool) {
	if x, ok := v.GetKind().(*FieldValue_Period); ok {
		return x.Period, true
	}
	return nil, false
}

// IsClientLocale 检查是否为客户端本地化类型
func IsClientLocale(v *FieldValue) (*ClientLocale, bool) {
	if x, ok := v.GetKind().(*FieldValue_ClientLocale); ok {
		return x.ClientLocale, true
	}
	return nil, false
}

// IsFieldValues 检查是否为字段值数组类型
func IsFieldValues(v *FieldValue) (*FieldValuesArray, bool) {
	if x, ok := v.GetKind().(*FieldValue_FieldValues); ok {
		return x.FieldValues, true
	}
	return nil, false
}

// IsContentSort 检查是否为内容排序类型
func IsContentSort(v *FieldValue) (*ContentSort, bool) {
	if x, ok := v.GetKind().(*FieldValue_ContentSort); ok {
		return x.ContentSort, true
	}
	return nil, false
}

// IsContentSource 检查是否为内容源类型
func IsContentSource(v *FieldValue) (*ContentSourceWithRuleArray, bool) {
	if x, ok := v.GetKind().(*FieldValue_ContentSource); ok {
		return x.ContentSource, true
	}
	return nil, false
}

// IsMFieldValue 检查是否为M字段值类型
func IsMFieldValue(v *FieldValue) (*MFieldValue, bool) {
	if x, ok := v.GetKind().(*FieldValue_MFieldValue); ok {
		return x.MFieldValue, true
	}
	return nil, false
}

// IsPrice 检查是否为价格类型
func IsPrice(v *FieldValue) (*PriceArray, bool) {
	if x, ok := v.GetKind().(*FieldValue_Price); ok {
		return x.Price, true
	}
	return nil, false
}

// IsRecommendSystem 检查是否为推荐系统类型
func IsRecommendSystem(v *FieldValue) (*RecommendSystem, bool) {
	if x, ok := v.GetKind().(*FieldValue_RecommendSystem); ok {
		return x.RecommendSystem, true
	}
	return nil, false
}

// IsGradientContentSource 检查是否为渐变内容源类型
func IsGradientContentSource(v *FieldValue) (*GradientContentSource, bool) {
	if x, ok := v.GetKind().(*FieldValue_GradientContentSource); ok {
		return x.GradientContentSource, true
	}
	return nil, false
}
