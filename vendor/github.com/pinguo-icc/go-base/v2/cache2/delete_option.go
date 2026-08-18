package cache2

type DeleteOption struct {
	*KeyPrefix
}

func (dOpt *DeleteOption) SetKeyPrefix(prefix string) *DeleteOption {
	p := KeyPrefix(prefix)
	dOpt.KeyPrefix = &p

	return dOpt
}

func MergeDeleteOptions(opts ...*DeleteOption) *DeleteOption {
	o := &DeleteOption{}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if opt.KeyPrefix != nil {
			o.KeyPrefix = opt.KeyPrefix
		}
	}

	return o
}
