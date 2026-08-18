package api

import fieldvalue "github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"

func (x *Category) GetTypeID() string {
	return x.Type
}

func (x *Category) GetID() string {
	return x.Id
}

func (x *Category) SetTypeID(v string) {
	x.Type = v
}

func (x *Category) SetID(v string) {
	x.Id = v
}

func (x *CategoryVersion) AppendLocalize(v *fieldvalue.Localize) {
	mtVersionLocker.Lock()
	defer mtVersionLocker.Unlock()
	x.Localize = append(x.Localize, v)
}
