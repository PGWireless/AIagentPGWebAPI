package api

import (
	"time"

	fdapi "github.com/pinguo-icc/field-definitions/api"

	fdpkg "github.com/pinguo-icc/field-definitions/pkg"
	fdfv "github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"
)

type FriendlyInput struct {
	ID        string                   `json:"id"`
	Type      string                   `json:"type"`
	Scope     string                   `json:"scope"`
	Base      map[string]interface{}   `json:"base"`
	Localized []map[string]interface{} `json:"localized"`
}

// ToMaterial 将友好型数据转换为素材数据
func ToMaterial(req *FriendlyInput, fields []*fdapi.Field) (*Material, error) {
	bfdm := map[string]*fdapi.Field{}
	lfdm := map[string]*fdapi.Field{}
	for _, v := range fields {
		if v.IsLocalized {
			lfdm[v.Code] = v
		} else {
			bfdm[v.Code] = v
		}
	}

	bfvs := map[string]*fdfv.FieldValue{}
	for k, v := range req.Base {
		fd, ok := bfdm[k]
		if !ok {
			continue
		}
		fv, err := fdfv.BuildFieldValue(fd, v)
		if err != nil {
			return nil, err
		}
		bfvs[k] = fv
	}
	localizes := []*fdfv.Localize{}
	for _, l := range req.Localized {
		cl := &fdfv.Localize{
			ClientLocale: &fdfv.ClientLocale{},
			Priority:     0,
			Custom:       map[string]*fdfv.FieldValue{},
		}
		fvs := map[string]*fdfv.FieldValue{}
		for k, v := range l {
			fd, ok := lfdm[k]
			if !ok {
				continue
			}
			fv, err := fdfv.BuildFieldValue(fd, v)
			if err != nil {
				return nil, err
			}
			fvs[k] = fv
		}

		if fv, ok := fvs[fdpkg.Code_ClientLocale]; ok {
			cl.ClientLocale = fv.GetClientLocale()
			delete(fvs, fdpkg.Code_ClientLocale)
		}
		if fv, ok := fvs[fdpkg.Code_Priority]; ok {
			cl.Priority = int32(fv.GetNumberInt())
			delete(fvs, fdpkg.Code_Priority)
		}
		cl.Custom = fvs
		localizes = append(localizes, cl)
	}

	defaultVersion := &MaterialVersion{
		Localize:  localizes,
		CreatedAt: time.Now().Unix(),
		UpdatedAt: time.Now().Unix(),
	}
	res := &Material{
		Type:     req.Type,
		Versions: []*MaterialVersion{defaultVersion},
		Scope:    req.Scope,
	}
	if fv, ok := bfvs["vip"]; ok {
		defaultVersion.Vip = int32(fv.GetNumberInt())
		delete(bfvs, "vip")
	}
	if fv, ok := bfvs["name"]; ok {
		defaultVersion.Name = fv.GetText()
		delete(bfvs, "name")
	}
	if fv, ok := bfvs["status"]; ok {
		defaultVersion.Status = fv.GetText()
		delete(bfvs, "status")
	}
	if fv, ok := bfvs["platform"]; ok {
		defaultVersion.Platform = fv.GetTextArray().GetV()
		delete(bfvs, "platform")
	}
	if fv, ok := bfvs["validDuration"]; ok {
		defaultVersion.ValidDuration = fv.GetPeriod()
		delete(bfvs, "validDuration")
	}
	if fv, ok := bfvs["clientVersion"]; ok {
		defaultVersion.ClientVersion = fv.GetVersion()
		delete(bfvs, "clientVersion")
	}
	defaultVersion.Custom = bfvs

	return res, nil
}

// FromMaterial 将友好型数据转换为素材数据
func FromMaterial(req *Material, fields []*fdapi.Field) (*FriendlyInput, error) {
	bfdm := map[string]*fdapi.Field{}
	lfdm := map[string]*fdapi.Field{}
	for _, v := range fields {
		if v.IsLocalized {
			lfdm[v.Code] = v
		} else {
			bfdm[v.Code] = v
		}
	}
	res := &FriendlyInput{
		ID:        req.Id,
		Type:      req.Type,
		Scope:     req.Scope,
		Base:      map[string]interface{}{},
		Localized: []map[string]interface{}{},
	}
	defaultVersion := req.Versions[0]
	res.Base["vip"] = defaultVersion.Vip
	res.Base["name"] = defaultVersion.Name
	res.Base["status"] = defaultVersion.Status
	res.Base["platform"] = defaultVersion.Platform
	res.Base["validDuration"] = defaultVersion.ValidDuration
	res.Base["clientVersion"] = defaultVersion.ClientVersion
	for k, v := range defaultVersion.Custom {
		fd, ok := bfdm[k]
		if !ok {
			continue
		}
		fv, err := fdfv.GetFieldValue(fd, v)
		if err != nil {
			return nil, err
		}
		res.Base[k] = fv
	}
	for _, l := range defaultVersion.Localize {
		localize := map[string]interface{}{}
		localize[fdpkg.Code_ClientLocale] = l.ClientLocale
		localize[fdpkg.Code_Priority] = l.Priority
		for k, v := range l.Custom {
			fd, ok := lfdm[k]
			if !ok {
				continue
			}
			fv, err := fdfv.GetFieldValue(fd, v)
			if err != nil {
				return nil, err
			}
			localize[k] = fv
		}
		res.Localized = append(res.Localized, localize)
	}

	return res, nil
}
