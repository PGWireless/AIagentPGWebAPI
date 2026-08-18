package cache2

type FindOrSetOption struct {
	FindOpt    *FindOption
	SaveOption *SaveOption
}

func FindOrSet() *FindOrSetOption { return &FindOrSetOption{} }

func (fs *FindOrSetOption) SetFindOption(opt *FindOption) *FindOrSetOption {
	fs.FindOpt = opt

	return fs
}

func (fs *FindOrSetOption) SetSaveOption(opt *SaveOption) *FindOrSetOption {
	fs.SaveOption = opt

	return fs
}

func MergeFindOrSetOptions(opts ...*FindOrSetOption) *FindOrSetOption {
	finds := make([]*FindOption, 0, len(opts))
	saves := make([]*SaveOption, 0, len(opts))
	for _, opt := range opts {
		if opt == nil {
			continue
		}

		if opt.FindOpt != nil {
			finds = append(finds, opt.FindOpt)
		}
		if opt.SaveOption != nil {
			saves = append(saves, opt.SaveOption)
		}
	}

	return &FindOrSetOption{
		FindOpt:    MergeFindOptions(finds...),
		SaveOption: MergeSaveOptions(saves...),
	}
}
