package pkg

// 系统字段code定义
const (
	Code_Name                  = "name"
	Code_ValidDuration         = "validDuration"
	Code_Platform              = "platform"
	Code_VIP                   = "vip"
	Code_ClientVersion         = "clientVersion"
	Code_ClientLocale          = "clientLocale"
	Code_Priority              = "priority"
	Code_Parent                = "parent"
	Code_Tag                   = "tag"
	Code_DataType              = "dataType"
	Code_SortRule              = "contentSort"
	Code_ContentSource         = "contentSources"
	Code_LimitNum              = "limitNum"
	Code_Summary               = "summary"
	Code_SourceID              = "sourceID"
	Code_Price                 = "price"
	Code_FreeTrial             = "freeTrial"
	Code_ContinuousSub         = "continuousSub"
	Code_SubscribeType         = "subscribeType"
	Code_RecommendSystem       = "recommendSystem"
	Code_GradientContentSource = "gradientContentSource"
)

// 系统保留字段code定义
const (
	Code_Reserved_PromotionMethod = "promotionMethod" // 商品促销方式
	Code_Reserved_TieredRule      = "tieredRule"      // 商品阶梯定价规则
	Code_Reserved_DiscountPrice   = "discountPrice"   // 商品优惠价格
	Code_Reserved_PurchaseLimit   = "purchaseLimit"   // 商品限购数
	Code_Reserved_IsPurchaseLimit = "isPurchaseLimit" // 是否限购
	Code_Reserved_iapProductId    = "iapProductId"    // 商品应用商店对应的商品id
	Code_Reserved_SPUCategory     = "spuCategory"     // 商品SPU
	Code_Reserved_PromotionPeriod = "promotionPeriod" // 促销时间
)
