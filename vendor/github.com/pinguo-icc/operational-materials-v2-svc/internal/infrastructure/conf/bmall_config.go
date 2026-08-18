package conf

import "strings"

const (
	runtimeTypeForceItem = "forceItem" // 强制为item类型,同一个数据可能有多种类型，打父包和子报
	platformIOS          = "iOS"
	platformAndroid      = "Android"
)

const (
	itemFieldDefaultId    = "_id"
	productFieldDefaultId = "_id"
)

type (
	// 打包配置
	BMallPack struct {
		Scope           map[string][]string
		PackDir         string
		DisplayDir      string
		DisplayJSONName string
		MapField        map[string]string
		MapLang         map[string]string
		Field           []*BMallPackField
		MapFileName     map[string]string
	}

	BMallPackField struct {
		ID                        string            // id 对应typeID
		PID                       string            // 对应的父类型id
		PackCode                  string            // 打包的code 只有需要打包的级别有
		Platform                  string            // 打包平台:iOS,Android
		LocalSupportCodes         []string          // 本地打包的code
		BaseSupportCodes          []string          // 基础打包的字段
		PBaseSupportCodes         []string          // 基础打包的字段,用于支持父级打包的
		ChildBaseSupportCodes     []string          // 基础打包的字段, 用于打资源包，当前数据即为父包也为子包
		BasePack                  []string          // 基础字段存放资源打包字段
		BaseDisplay               []string          // 基础字段存放内容打包字段
		LocalPack                 []string          // 本地化字段存放资源打包字段
		LocalDisplay              []string          // 本地化字段存放内容打包字段
		BaseItemDisplay           string            // 在父包里面存子包的 内容打包字段， 是BMall迁移ops 合并父包和子包后的产物
		DisplayIDType             string            // 显示包里面id类型
		FileMapNameCodes          map[string]string // 文件类型用其他字段命名
		ReNameField               map[string]string // 用其他字段命名
		ItemField                 string            // 既是父包也是子包，display.json 的item id 取值字段
		ProductIDField            string            // display.json productId 取值字段
		RuntimeType               string            // 运行时类型，动态设置，用于判断当前正处于打什么类型的包，和ItemField 关联
		DftDescName               bool              // 默认语言下desc是否用name代替
		DftName                   bool              // 默认语言下打包的Name是否用name代替(默认使用 displayName 赋值)
		CopyNameToDesc            bool              // 拷贝name到description字段
		PackNotHaveDisplay        bool              // 包信息不包含display文件
		BaseDisplayCopyNameToDesc bool              // 基础display文件，拷贝name到description字段
		NotContainPackPath        bool              // 打资源包时,不打包当前路径,默认要打
		NotContainDisplayPackPath bool              // 打 display包时,不打包当前路径,默认要打
		PackDestDirUseItemID      bool              //打资源包时，true 时根目录使用 itemID，否则使用 productID
		ForceShowProductId        bool              // 展示数据打包 强制display.json 显示productID
	}
)

func (b *BMallPack) GetByID(id, platform string) *BMallPackField {
	for _, f := range b.Field {
		if f.ID == id && platform == f.Platform {
			return f
		}
	}
	//如果没有配置到对应的平台，则只通过 ID 匹配
	for _, f := range b.Field {
		if f.ID == id {
			return f
		}
	}

	return nil
}

func (b *BMallPack) GetListByID(id string) []*BMallPackField {
	var res []*BMallPackField
	for _, f := range b.Field {
		if f.ID == id {
			res = append(res, f)
		}
	}
	return res
}

func (b *BMallPack) InScope(scope string) bool {
	return b.Scope[strings.ToLower(scope)] != nil
}

func (b *BMallPack) GetByScopeID(scope, id string) []*BMallPackField {
	scopeIDs, has := b.Scope[strings.ToLower(scope)]
	if !has {
		return nil
	}

	hasID := false
	for _, tmpId := range scopeIDs {
		if id == tmpId {
			hasID = true

			break
		}
	}

	if !hasID {
		return nil
	}

	return b.GetListByID(id)
}

func (b *BMallPack) GetLang(lang string) string {
	kLan := strings.ToLower(lang)
	if v, has := b.MapLang[kLan]; has {
		return v
	}

	return lang
}

func (b *BMallPack) GetFilenameCode(code string) string {
	k := strings.ToLower(code)
	if v, has := b.MapFileName[k]; has {
		return v
	}

	return ""
}

func (b *BMallPackField) IsProductID() bool {
	return b.PackCode != ""
}

func (b *BMallPackField) InBaseSupportCodes(code string) bool {
	return inSupportCodes(b.BaseSupportCodes, code)
}

func (b *BMallPackField) InLocalSupportCodes(code string) bool {
	return inSupportCodes(b.LocalSupportCodes, code)
}

func inSupportCodes[T ~string](codes []T, code T) bool {
	for _, tmpCode := range codes {
		if code == tmpCode {
			return true
		}
	}

	return false
}

func (b *BMallPackField) IsSticker() bool {
	const unityStaticStickerID = "unityStaticSticker"
	return b.ID == unityStaticStickerID
}

func (b *BMallPackField) GetFileNameCode(code string) string {
	return b.FileMapNameCodes[code]
}

func (b *BMallPackField) GetReNameField(code string) string {
	return b.ReNameField[code]
}

func (b *BMallPackField) SetRuntimeTypeForceItem() {
	b.RuntimeType = runtimeTypeForceItem
}

func (b *BMallPackField) IsRuntimeTypeForceItem() bool {
	return b.RuntimeType == runtimeTypeForceItem
}

func (b *BMallPackField) ResetRuntimeType() {
	b.RuntimeType = ""
}

func (b *BMallPackField) UseCustomItemField() bool {
	return b.ItemField != "" && b.ItemField != itemFieldDefaultId
}

func (b *BMallPackField) UseCustomProductField() bool {
	return b.ProductIDField != "" && b.ProductIDField != productFieldDefaultId
}
