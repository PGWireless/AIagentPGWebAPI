package bmallsdk

const (
	PackageTypeFilter             PackageType = 1  // 滤镜(旧时特效)
	PackageTypeUnitySticker       PackageType = 31 // 主题贴纸
	PackageTypeUnityStyle         PackageType = 32 // 相机侧风格妆
	PackageTypeUnityStyleEdit     PackageType = 42 // 编辑侧风格妆
	PackageTypeUnityBlur          PackageType = 33 // 虚化镜头
	PackageTypeUnityLight         PackageType = 34 // 光斑形状
	PackageTypeUnityStaticSticker PackageType = 35 // 静态贴纸
	PackageTypeUnityBackground    PackageType = 36 // 背景主题模板
	PackageTypeUnitySketch        PackageType = 37 // 描边样式
	PackageTypeUnityMakeup        PackageType = 38 // 自定妆
	PackageTypeUnityMakeupColor   PackageType = 39 // 自定妆颜色,眉毛,腮红
	PackageTypeUnityMosaic        PackageType = 50 // 马赛克
	PackageTypeUnityGraffiti      PackageType = 51 // 涂鸦
	PackageTypeUnityEffect        PackageType = 52 // 新特效
	PackageTypeUnityFont          PackageType = 60 // 字体

	ItemTypeNone             ItemType = ""           // unity 素材,有一些item没有定义item type,
	ItemTypeTP               ItemType = "tp"         // 海报模板
	ItemTypeST               ItemType = "st"         // 贴纸
	ItemTypeCT               ItemType = "ct"         // 贴纸分类
	ItemTypeCB               ItemType = "cb"         // c币
	ItemTypeUST              ItemType = "ust"        // unity 贴纸
	ItemTypeFT               ItemType = "ft"         // 特效,滤镜
	ItemTypeEFT              ItemType = "eft"        // 新特效
	ItemTypeFont             ItemType = "font"       // 字体
	ItemTypeSFT              ItemType = "sft"        // 大片特效
	ItemTypeSS               ItemType = "ss"         // 静态贴纸
	ItemTypePIP              ItemType = "pip"        // 情景模版
	ItemTypePT               ItemType = "pt"         // 拼图
	ItemTypeGIF              ItemType = "gif"        // 动太贴图
	ItemTypeMosaic           ItemType = "mosaic"     // 马赛克
	ItemTypeGraffiti         ItemType = "graffiti"   // 涂鸦
	ItemTypeInfaceTutorial   ItemType = "tutorial"   // 互动教程,inface
	ItemTypeInfaceBackground ItemType = "background" // 换背景,inface
	ItemTypeInfaceBrush      ItemType = "brush"      // 画笔,inface
	ItemTypeInfaceEffects    ItemType = "effects"    // 特效,inface
	ItemTypeInfacePalette    ItemType = "palette"    // 照片调色-预设,inface
	ItemTypeInfaceSticker    ItemType = "sticker"    // 贴纸,inface
	ItemTypeInfaceStripes    ItemType = "stripes"    // 纹理,inface
)

type PackageAndItemTypes struct {
	PackageType                PackageType
	ItemType                   ItemType
	Title                      string
	IsOnePackageMatchToOneItem bool
}

var definitions = make(map[string][]PackageAndItemTypes)

func init() {
	definitions["camera360"] = []PackageAndItemTypes{
		PackageAndItemTypes{
			PackageType: PackageTypeFilter,
			ItemType:    ItemTypeFT,
			Title:       "滤镜",
		},
		PackageAndItemTypes{
			PackageType:                PackageTypeUnitySticker,
			ItemType:                   ItemTypeNone,
			Title:                      "主题贴纸",
			IsOnePackageMatchToOneItem: true,
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityStyle,
			ItemType:    ItemTypeNone,
			Title:       "相机侧风格妆",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityStyleEdit,
			ItemType:    ItemTypeNone,
			Title:       "编辑页风格妆",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityBlur,
			ItemType:    ItemTypeNone,
			Title:       "虚化镜头",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityLight,
			ItemType:    ItemTypeNone,
			Title:       "光斑形状",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityStaticSticker,
			ItemType:    ItemTypeNone,
			Title:       "静态贴纸",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityBackground,
			ItemType:    ItemTypeNone,
			Title:       "背景主题模板",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnitySketch,
			ItemType:    ItemTypeNone,
			Title:       "描边样式",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityMakeup,
			ItemType:    ItemTypeNone,
			Title:       "自定妆",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityMakeupColor,
			ItemType:    ItemTypeNone,
			Title:       "自定妆颜色",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityMosaic,
			ItemType:    ItemTypeMosaic,
			Title:       "马赛克",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityGraffiti,
			ItemType:    ItemTypeGraffiti,
			Title:       "涂鸦",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityEffect,
			ItemType:    ItemTypeEFT,
			Title:       "新特效",
		},
		PackageAndItemTypes{
			PackageType: PackageTypeUnityFont,
			ItemType:    ItemTypeNone,
			Title:       "字体",
		},
	}
}

func GetPackageOptionsByAppName(appName string) []PackageAndItemTypes {
	return definitions[appName]
}
