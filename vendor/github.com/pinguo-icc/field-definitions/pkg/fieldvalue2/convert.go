package fieldvalue2

import "github.com/pinguo-icc/field-definitions/pkg/fieldvalue"

func ConvertFile(v *fieldvalue.File) *File {
	return &File{
		Uri:       v.Uri,
		Url:       v.Url,
		Ext:       v.Ext,
		Size:      v.Size,
		Expire:    v.Expire,
		IsPrivate: v.IsPrivate,
		Path:      v.Path,
	}
}
func ToFile(v *File) *fieldvalue.File {
	return &fieldvalue.File{
		Uri:       v.Uri,
		Url:       v.Url,
		Ext:       v.Ext,
		Size:      v.Size,
		Expire:    v.Expire,
		IsPrivate: v.IsPrivate,
		Path:      v.Path,
	}
}
func ConvertImage(v *fieldvalue.Image) *Image {
	return &Image{
		Uri:       v.Uri,
		Url:       v.Url,
		Ext:       v.Ext,
		Size:      v.Size,
		Expire:    v.Expire,
		IsPrivate: v.IsPrivate,
		Width:     v.Width,
		Height:    v.Height,
		Path:      v.Path,
	}
}
func ToImage(v *Image) *fieldvalue.Image {
	return &fieldvalue.Image{
		Uri:       v.Uri,
		Url:       v.Url,
		Ext:       v.Ext,
		Size:      v.Size,
		Expire:    v.Expire,
		IsPrivate: v.IsPrivate,
		Width:     v.Width,
		Height:    v.Height,
		Path:      v.Path,
	}
}
func ConvertVideo(v *fieldvalue.Video) *Video {
	return &Video{
		Uri:        v.Uri,
		Url:        v.Url,
		Ext:        v.Ext,
		Size:       v.Size,
		Expire:     v.Expire,
		IsPrivate:  v.IsPrivate,
		Width:      v.Width,
		Height:     v.Height,
		Path:       v.Path,
		Screenshot: ConvertImage(v.Screenshot),
	}
}
func ToVideo(v *Video) *fieldvalue.Video {
	return &fieldvalue.Video{
		Uri:        v.Uri,
		Url:        v.Url,
		Ext:        v.Ext,
		Size:       v.Size,
		Expire:     v.Expire,
		IsPrivate:  v.IsPrivate,
		Width:      v.Width,
		Height:     v.Height,
		Path:       v.Path,
		Screenshot: ToImage(v.Screenshot),
	}
}

func ConvertMFieldValue(v *fieldvalue.FieldValues) *MFieldValue {
	data := map[string]*FieldValue{}
	for k, item := range v.V {
		data[k] = ConvertFieldValue(item)
	}
	return &MFieldValue{V: data}
}
func ToMFieldValue(v *MFieldValue) *fieldvalue.FieldValues {
	data := map[string]*fieldvalue.FieldValue{}
	for k, item := range v.V {
		data[k] = ToFieldValue(item)
	}
	return &fieldvalue.FieldValues{V: data}
}

func ConvertPackInfo(v *fieldvalue.PackInfo) *PackInfo {
	items := make([]*MFieldValue, 0, len(v.Items))
	for _, item := range v.Items {
		items = append(items, ConvertMFieldValue(item))
	}

	return &PackInfo{
		PackInfo: ConvertFile(v.PackInfo),
		Items:    items,
	}
}
func ToPackInfo(v *PackInfo) *fieldvalue.PackInfo {
	items := make([]*fieldvalue.FieldValues, 0, len(v.Items))
	for _, item := range v.Items {
		items = append(items, ToMFieldValue(item))
	}

	return &fieldvalue.PackInfo{
		PackInfo: ToFile(v.PackInfo),
		Items:    items,
	}
}

func ConvertReferenceType(v fieldvalue.ReferenceType) ReferenceType {
	return ReferenceType(v)
}
func ToReferenceType(v ReferenceType) fieldvalue.ReferenceType {
	return fieldvalue.ReferenceType(v)
}

func ConvertReference(v *fieldvalue.Reference) *Reference {
	packInfo := map[string]*File{}
	for k, item := range v.PackInfo {
		packInfo[k] = ConvertFile(item)
	}

	return &Reference{
		Value:    v.Value,
		IsPack:   v.IsPack,
		PkgUrl:   v.PkgUrl,
		PackInfo: packInfo,
		Type:     ConvertReferenceType(v.Type),
	}
}
func ToReference(v *Reference) *fieldvalue.Reference {
	packInfo := map[string]*fieldvalue.File{}
	for k, item := range v.PackInfo {
		packInfo[k] = ToFile(item)
	}

	return &fieldvalue.Reference{
		Value:    v.Value,
		IsPack:   v.IsPack,
		PkgUrl:   v.PkgUrl,
		PackInfo: packInfo,
		Type:     ToReferenceType(v.Type),
	}
}

func ConvertClientVersion(v *fieldvalue.ClientVersion) *ClientVersion {
	return &ClientVersion{
		Min:         v.Min,
		Max:         v.Max,
		Unsupported: v.Unsupported,
	}
}
func ToClientVersion(v *ClientVersion) *fieldvalue.ClientVersion {
	return &fieldvalue.ClientVersion{
		Min:         v.Min,
		Max:         v.Max,
		Unsupported: v.Unsupported,
	}
}

func ConvertVersion(v *fieldvalue.Version) *Version {
	data := map[string]*ClientVersion{}
	for k, item := range v.V {
		data[k] = ConvertClientVersion(item)
	}
	return &Version{
		V: data,
	}
}
func ToVersion(v *Version) *fieldvalue.Version {
	data := map[string]*fieldvalue.ClientVersion{}
	for k, item := range v.V {
		data[k] = ToClientVersion(item)
	}
	return &fieldvalue.Version{
		V: data,
	}
}

func ConvertGotoLink(v *fieldvalue.GotoLink) *GotoLink {
	data := &GotoLink{
		Type:   "",
		Urls:   []*GotoLink_Url{},
		Params: []*GotoLink_Parameter{},
		Html5:  &GotoLink_HTML5{},
	}
	for _, item := range v.Urls {
		data.Urls = append(data.Urls, &GotoLink_Url{
			Client: item.Client,
			Url:    item.Url,
		})
	}
	for _, item := range v.Params {
		data.Params = append(data.Params, &GotoLink_Parameter{
			Label: item.Label,
			Value: item.Value,
			Type:  item.Type,
		})
	}
	if v.Html5 != nil {
		data.Html5 = &GotoLink_HTML5{
			Id:   v.Html5.Id,
			Name: v.Html5.Name,
		}
	}
	return data
}

func ToGotoLink(v *GotoLink) *fieldvalue.GotoLink {
	data := &fieldvalue.GotoLink{
		Type:   "",
		Urls:   []*fieldvalue.GotoLink_Url{},
		Params: []*fieldvalue.GotoLink_Parameter{},
		Html5:  &fieldvalue.GotoLink_HTML5{},
	}
	for _, item := range v.Urls {
		data.Urls = append(data.Urls, &fieldvalue.GotoLink_Url{
			Client: item.Client,
			Url:    item.Url,
		})
	}
	for _, item := range v.Params {
		data.Params = append(data.Params, &fieldvalue.GotoLink_Parameter{
			Label: item.Label,
			Value: item.Value,
			Type:  item.Type,
		})
	}
	if v.Html5 != nil {
		data.Html5 = &fieldvalue.GotoLink_HTML5{
			Id:   v.Html5.Id,
			Name: v.Html5.Name,
		}
	}
	return data
}

func ConvertPeriod(v *fieldvalue.Period) *Period {
	return &Period{
		Begin: v.Begin,
		End:   v.End,
	}
}
func ToPeriod(v *Period) *fieldvalue.Period {
	return &fieldvalue.Period{
		Begin: v.Begin,
		End:   v.End,
	}
}

func ConvertClientLocale(v *fieldvalue.ClientLocale) *ClientLocale {
	return &ClientLocale{
		Typ:      v.Typ,
		Selected: v.Selected,
	}
}
func ToClientLocale(v *ClientLocale) *fieldvalue.ClientLocale {
	return &fieldvalue.ClientLocale{
		Typ:      v.Typ,
		Selected: v.Selected,
	}
}

func ConvertContentSort(v *fieldvalue.ContentSort) *ContentSort {
	sortRule := make([]*SortRule, 0, len(v.SortRule))
	for _, item := range v.SortRule {
		sortRule = append(sortRule, ConvertSortRule(item))
	}
	return &ContentSort{
		SortType:       ContentSort_SortType(v.SortType),
		SortRule:       sortRule,
		GroupLimit:     v.GroupLimit,
		InnerGroupSort: ContentSort_SortType(v.InnerGroupSort),
	}
}
func ToContentSort(v *ContentSort) *fieldvalue.ContentSort {
	sortRule := make([]*fieldvalue.SortRule, 0, len(v.SortRule))
	for _, item := range v.SortRule {
		sortRule = append(sortRule, ToSortRule(item))
	}
	return &fieldvalue.ContentSort{
		SortType:       fieldvalue.ContentSort_SortType(v.SortType),
		SortRule:       sortRule,
		GroupLimit:     v.GroupLimit,
		InnerGroupSort: fieldvalue.ContentSort_SortType(v.InnerGroupSort),
	}
}

func ConvertContentSource(v *fieldvalue.ContentSource) *ContentSource {
	properties := make([]*ContentSource_Property, 0, len(v.Properties))
	for _, item := range v.Properties {
		properties = append(properties, &ContentSource_Property{
			Code:  item.Code,
			Op:    item.Op,
			Value: item.Value,
			Type:  item.Type,
		})
	}
	return &ContentSource{
		Type:       v.Type,
		Properties: properties,
	}
}
func ToContentSource(v *ContentSource) *fieldvalue.ContentSource {
	properties := make([]*fieldvalue.ContentSource_Property, 0, len(v.Properties))
	for _, item := range v.Properties {
		properties = append(properties, &fieldvalue.ContentSource_Property{
			Code:  item.Code,
			Op:    item.Op,
			Value: item.Value,
			Type:  item.Type,
		})
	}
	return &fieldvalue.ContentSource{
		Type:       v.Type,
		Properties: properties,
	}
}

func ConvertSortRule(v *fieldvalue.SortRule) *SortRule {
	return &SortRule{
		StatisticID: v.StatisticID,
		Mode:        SortRule_Mode(v.Mode),
		Type:        v.Type,
	}
}

func ToSortRule(v *SortRule) *fieldvalue.SortRule {
	return &fieldvalue.SortRule{
		StatisticID: v.StatisticID,
		Mode:        fieldvalue.SortRule_Mode(v.Mode),
		Type:        v.Type,
	}
}

func ConvertContentSourceWithRule(v *fieldvalue.ContentSourceWithRule) *ContentSourceWithRule {
	dataObtainRule := make([]*SortRule, 0, len(v.DataObtainRule))
	for _, item := range v.DataObtainRule {
		dataObtainRule = append(dataObtainRule, ConvertSortRule(item))
	}
	sortRule := make([]*SortRule, 0, len(v.SortRules))
	for _, item := range v.SortRules {
		sortRule = append(sortRule, ConvertSortRule(item))
	}
	return &ContentSourceWithRule{
		Ratio:             v.Ratio,
		Contentsource:     ConvertContentSource(v.Contentsource),
		ContentSourceName: v.ContentSourceName,
		DataObtainRule:    dataObtainRule,
		SortRules:         sortRule,
	}
}
func ToContentSourceWithRule(v *ContentSourceWithRule) *fieldvalue.ContentSourceWithRule {
	dataObtainRule := make([]*fieldvalue.SortRule, 0, len(v.DataObtainRule))
	for _, item := range v.DataObtainRule {
		dataObtainRule = append(dataObtainRule, ToSortRule(item))
	}
	sortRule := make([]*fieldvalue.SortRule, 0, len(v.SortRules))
	for _, item := range v.SortRules {
		sortRule = append(sortRule, ToSortRule(item))
	}
	return &fieldvalue.ContentSourceWithRule{
		Ratio:             v.Ratio,
		Contentsource:     ToContentSource(v.Contentsource),
		ContentSourceName: v.ContentSourceName,
		DataObtainRule:    dataObtainRule,
		SortRules:         sortRule,
	}
}

func ConvertPrice(v *fieldvalue.Price) *Price {
	prices := make([]*CurrencyPrice, 0, len(v.Prices))
	for _, price := range v.Prices {
		activePrice := make([]*ActivePrice, 0, len(price.ActivePrice))
		for _, activeprice := range price.ActivePrice {
			activePrice = append(activePrice, &ActivePrice{
				Price:  activeprice.Price,
				Period: ConvertPeriod(activeprice.Period),
			})
		}
		prices = append(prices, &CurrencyPrice{
			Currency:    price.Currency,
			Price:       price.Price,
			ActivePrice: activePrice,
			Local: &ClientLocale{
				Typ:      price.Local.Typ,
				Selected: price.Local.Selected,
			},
		})
	}
	data := &Price{
		Channel:   v.Channel,
		ProductID: v.ProductID,
		Prices:    prices,
	}
	if v.GooglePriceExtras != nil {
		data.GooglePriceExtras = &GooglePriceExtras{
			BasePlanId: v.GooglePriceExtras.BasePlanId,
			DiscountId: v.GooglePriceExtras.DiscountId,
			Type:       v.GooglePriceExtras.Type,
		}
	}

	return data
}

func ToPrice(v *Price) *fieldvalue.Price {
	prices := make([]*fieldvalue.CurrencyPrice, 0, len(v.Prices))
	for _, price := range v.Prices {
		activePrice := make([]*fieldvalue.ActivePrice, 0, len(price.ActivePrice))
		for _, activeprice := range price.ActivePrice {
			activePrice = append(activePrice, &fieldvalue.ActivePrice{
				Price:  activeprice.Price,
				Period: ToPeriod(activeprice.Period),
			})
		}
		prices = append(prices, &fieldvalue.CurrencyPrice{
			Currency:    price.Currency,
			Price:       price.Price,
			ActivePrice: activePrice,
			Local: &fieldvalue.ClientLocale{
				Typ:      price.Local.Typ,
				Selected: price.Local.Selected,
			},
		})
	}
	data := &fieldvalue.Price{
		Channel:   v.Channel,
		ProductID: v.ProductID,
		Prices:    prices,
	}
	if v.GooglePriceExtras != nil {
		data.GooglePriceExtras = &fieldvalue.GooglePriceExtras{
			BasePlanId: v.GooglePriceExtras.BasePlanId,
			DiscountId: v.GooglePriceExtras.DiscountId,
			Type:       v.GooglePriceExtras.Type,
		}
	}

	return data
}

func ConvertRecommendSystem(v *fieldvalue.RecommendSystem) *RecommendSystem {
	return &RecommendSystem{
		IsEnable: v.IsEnable,
		ModelId:  v.ModelId,
	}
}

func ToRecommendSystem(v *RecommendSystem) *fieldvalue.RecommendSystem {
	return &fieldvalue.RecommendSystem{
		IsEnable: v.IsEnable,
		ModelId:  v.ModelId,
	}
}

func ConvertGradientContentSource(v *fieldvalue.GradientContentSource) *GradientContentSource {
	return &GradientContentSource{
		Contentsource: ConvertContentSource(v.Contentsource),
	}
}

func ToGradientContentSource(v *GradientContentSource) *fieldvalue.GradientContentSource {
	return &fieldvalue.GradientContentSource{
		Contentsource: ToContentSource(v.Contentsource),
	}
}

func ConvertFieldValue(v *fieldvalue.FieldValue) *FieldValue {
	if v == nil {
		return nil
	}
	res := &FieldValue{}

	// 布尔值
	if v.Bool != nil {
		res.Kind = &FieldValue_Bool{Bool: *v.Bool}
		return res
	}

	// 布尔数组
	if v.BoolArray != nil {
		res.Kind = &FieldValue_BoolArray{BoolArray: &BoolArray{V: v.BoolArray}}
		return res
	}

	// 文本
	if v.Text != nil {
		res.Kind = &FieldValue_Text{Text: *v.Text}
		return res
	}

	// 文本数组
	if v.TextArray != nil {
		res.Kind = &FieldValue_TextArray{TextArray: &TextArray{V: v.TextArray}}
		return res
	}

	// 整数
	if v.NumberInt != nil {
		res.Kind = &FieldValue_NumberInt{NumberInt: *v.NumberInt}
		return res
	}

	// 整数数组
	if v.NumberIntArray != nil {
		res.Kind = &FieldValue_NumberIntArray{NumberIntArray: &NumberIntArray{V: v.NumberIntArray}}
		return res
	}

	// 浮点数
	if v.NumberFloat != nil {
		res.Kind = &FieldValue_NumberFloat{NumberFloat: *v.NumberFloat}
		return res
	}

	// 浮点数数组
	if v.NumberFloatArray != nil {
		res.Kind = &FieldValue_NumberFloatArray{NumberFloatArray: &NumberFloatArray{V: v.NumberFloatArray}}
		return res
	}

	// 文件
	if v.File != nil {
		res.Kind = &FieldValue_File{File: ConvertFile(v.File)}
		return res
	}

	// 图片
	if v.Image != nil {
		res.Kind = &FieldValue_Image{Image: ConvertImage(v.Image)}
		return res
	}

	// 视频
	if v.Video != nil {
		res.Kind = &FieldValue_Video{Video: ConvertVideo(v.Video)}
		return res
	}

	// 引用
	if v.Reference != nil {
		res.Kind = &FieldValue_Reference{Reference: ConvertReference(v.Reference)}
		return res
	}

	// 版本
	if v.Version != nil {
		res.Kind = &FieldValue_Version{Version: ConvertVersion(v.Version)}
		return res
	}

	// 包信息
	if v.PackInfo != nil {
		res.Kind = &FieldValue_PackInfo{PackInfo: ConvertPackInfo(v.PackInfo)}
		return res
	}

	// 跳转链接
	if v.GotoLink != nil {
		res.Kind = &FieldValue_GotoLink{GotoLink: ConvertGotoLink(v.GotoLink)}
		return res
	}

	// 时间段
	if v.Period != nil {
		res.Kind = &FieldValue_Period{Period: ConvertPeriod(v.Period)}
		return res
	}

	// 客户端本地化
	if v.ClientLocale != nil {
		res.Kind = &FieldValue_ClientLocale{ClientLocale: ConvertClientLocale(v.ClientLocale)}
		return res
	}

	// 字段值数组
	if v.FieldValues != nil {
		data := make([]*MFieldValue, 0, len(v.FieldValues))
		for _, v := range v.FieldValues {
			data = append(data, ConvertMFieldValue(v))
		}
		res.Kind = &FieldValue_FieldValues{FieldValues: &FieldValuesArray{V: data}}
		return res
	}

	// 内容排序
	if v.ContentSort != nil {
		res.Kind = &FieldValue_ContentSort{ContentSort: ConvertContentSort(v.ContentSort)}
		return res
	}

	// 内容源
	if v.ContentSource != nil {
		data := make([]*ContentSourceWithRule, 0, len(v.ContentSource))
		for _, v := range v.ContentSource {
			data = append(data, ConvertContentSourceWithRule(v))
		}
		res.Kind = &FieldValue_ContentSource{ContentSource: &ContentSourceWithRuleArray{V: data}}
		return res
	}

	// M字段值
	if v.MFieldValue != nil {
		data := map[string]*FieldValue{}
		for k, v := range v.MFieldValue.GetV() {
			data[k] = ConvertFieldValue(v)
		}
		res.Kind = &FieldValue_MFieldValue{MFieldValue: &MFieldValue{V: data}}
		return res
	}

	// 价格
	if v.Price != nil {
		data := make([]*Price, 0, len(v.Price))
		for _, v := range v.Price {
			data = append(data, ConvertPrice(v))
		}
		res.Kind = &FieldValue_Price{Price: &PriceArray{V: data}}
		return res
	}

	// 推荐系统
	if v.RecommendSystem != nil {
		res.Kind = &FieldValue_RecommendSystem{RecommendSystem: ConvertRecommendSystem(v.RecommendSystem)}
		return res
	}

	// 渐变内容源
	if v.GradientContentSource != nil {
		res.Kind = &FieldValue_GradientContentSource{GradientContentSource: ConvertGradientContentSource(v.GradientContentSource)}
		return res
	}

	return res
}

func ToFieldValue(v *FieldValue) *fieldvalue.FieldValue {
	if v == nil {
		return nil
	}
	res := &fieldvalue.FieldValue{}

	// 布尔值
	if v, ok := v.GetKind().(*FieldValue_Bool); ok {
		res.Bool = &v.Bool
		return res
	}

	// 布尔数组
	if v, ok := v.GetKind().(*FieldValue_BoolArray); ok {
		res.BoolArray = v.BoolArray.V
		return res
	}

	// 文本
	if v, ok := v.GetKind().(*FieldValue_Text); ok {
		res.Text = &v.Text
		return res
	}

	// 文本数组
	if v, ok := v.GetKind().(*FieldValue_TextArray); ok {
		res.TextArray = v.TextArray.V
		return res
	}

	// 整数
	if v, ok := v.GetKind().(*FieldValue_NumberInt); ok {
		res.NumberInt = &v.NumberInt
		return res
	}

	// 整数数组
	if v, ok := v.GetKind().(*FieldValue_NumberIntArray); ok {
		res.NumberIntArray = v.NumberIntArray.V
		return res
	}

	// 浮点数
	if v, ok := v.GetKind().(*FieldValue_NumberFloat); ok {
		res.NumberFloat = &v.NumberFloat
		return res
	}

	// 浮点数数组
	if v, ok := v.GetKind().(*FieldValue_NumberFloatArray); ok {
		res.NumberFloatArray = v.NumberFloatArray.V
		return res
	}

	// 文件
	if v, ok := v.GetKind().(*FieldValue_File); ok {
		res.File = ToFile(v.File)
		return res
	}

	// 图片
	if v, ok := v.GetKind().(*FieldValue_Image); ok {
		res.Image = ToImage(v.Image)
		return res
	}

	// 视频
	if v, ok := v.GetKind().(*FieldValue_Video); ok {
		res.Video = ToVideo(v.Video)
		return res
	}

	// 引用
	if v, ok := v.GetKind().(*FieldValue_Reference); ok {
		res.Reference = ToReference(v.Reference)
		return res
	}

	// 版本
	if v, ok := v.GetKind().(*FieldValue_Version); ok {
		res.Version = ToVersion(v.Version)
		return res
	}

	// 包信息
	if v, ok := v.GetKind().(*FieldValue_PackInfo); ok {
		res.PackInfo = ToPackInfo(v.PackInfo)
		return res
	}

	// 跳转链接
	if v, ok := v.GetKind().(*FieldValue_GotoLink); ok {
		res.GotoLink = ToGotoLink(v.GotoLink)
		return res
	}

	// 时间段
	if v, ok := v.GetKind().(*FieldValue_Period); ok {
		res.Period = ToPeriod(v.Period)
		return res
	}

	// 客户端本地化
	if v, ok := v.GetKind().(*FieldValue_ClientLocale); ok {
		res.ClientLocale = ToClientLocale(v.ClientLocale)
		return res
	}

	// 字段值数组
	if v, ok := v.GetKind().(*FieldValue_FieldValues); ok {
		data := make([]*fieldvalue.FieldValues, 0, len(v.FieldValues.V))
		for _, v := range v.FieldValues.V {
			data = append(data, ToMFieldValue(v))
		}
		res.FieldValues = data
		return res
	}

	// 内容排序
	if v, ok := v.GetKind().(*FieldValue_ContentSort); ok {
		res.ContentSort = ToContentSort(v.ContentSort)
		return res
	}

	// 内容源
	if v, ok := v.GetKind().(*FieldValue_ContentSource); ok {
		data := make([]*fieldvalue.ContentSourceWithRule, 0, len(v.ContentSource.V))
		for _, v := range v.ContentSource.V {
			data = append(data, ToContentSourceWithRule(v))
		}
		res.ContentSource = data
		return res
	}

	// M字段值
	if v, ok := v.GetKind().(*FieldValue_MFieldValue); ok {
		data := map[string]*fieldvalue.FieldValue{}
		for k, v := range v.MFieldValue.GetV() {
			data[k] = ToFieldValue(v)
		}
		res.MFieldValue = &fieldvalue.FieldValues{
			V: data,
		}
		return res
	}

	// 价格
	if v, ok := v.GetKind().(*FieldValue_Price); ok {
		data := make([]*fieldvalue.Price, 0, len(v.Price.V))
		for _, v := range v.Price.V {
			data = append(data, ToPrice(v))
		}
		res.Price = data
		return res
	}

	// 推荐系统
	if v, ok := v.GetKind().(*FieldValue_RecommendSystem); ok {
		res.RecommendSystem = ToRecommendSystem(v.RecommendSystem)
		return res
	}

	// 渐变内容源
	if v, ok := v.GetKind().(*FieldValue_GradientContentSource); ok {
		res.GradientContentSource = ToGradientContentSource(v.GradientContentSource)
		return res
	}

	return res
}
