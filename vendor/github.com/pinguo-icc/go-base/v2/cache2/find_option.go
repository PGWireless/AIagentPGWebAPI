package cache2

type FindOption struct {
	*KeyPrefix
	Unmarshaler
	// FindOrSet/FindOrSet 方法redis 查找缓存错误时忽略错误，继续调用finder
	FindOrSetIgnore *bool
	// 初始化结果变量，例如当Unmarshaler 为proto时需要初始化
	InitResultVariable *bool
}

func Find() *FindOption { return &FindOption{} }

func (fOpt *FindOption) SetKeyPrefix(prefix string) *FindOption {
	p := KeyPrefix(prefix)
	fOpt.KeyPrefix = &p

	return fOpt
}

func (fOpt *FindOption) SetFindOrSetIgnoreTrue() *FindOption {
	v := true
	fOpt.FindOrSetIgnore = &v

	return fOpt
}

func (fOpt *FindOption) SetInitResultVariable() *FindOption {
	v := true
	fOpt.InitResultVariable = &v

	return fOpt
}

func (fOpt *FindOption) SetUnmarshaler(fn Unmarshaler) *FindOption {
	fOpt.Unmarshaler = fn

	return fOpt
}

func MergeFindOptions(opts ...*FindOption) *FindOption {
	o := &FindOption{}
	for _, opt := range opts {
		if opt == nil {
			continue
		}

		if opt.KeyPrefix != nil {
			o.KeyPrefix = opt.KeyPrefix
		}

		if opt.Unmarshaler != nil {
			o.Unmarshaler = opt.Unmarshaler
		}

		if opt.FindOrSetIgnore != nil {
			o.FindOrSetIgnore = opt.FindOrSetIgnore
		}

		if opt.InitResultVariable != nil {
			o.InitResultVariable = opt.InitResultVariable
		}

	}

	return o
}
