package cache

type FindOption struct {
	*KeyPrefix
	Unmarshaler
}

func Find() *FindOption { return &FindOption{} }

func (fOpt *FindOption) SetKeyPrefix(prefix string) *FindOption {
	p := KeyPrefix(prefix)
	fOpt.KeyPrefix = &p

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
	}

	return o
}
