package api

import (
	"fmt"

	fieldvalue "github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"
	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/kratos-library/v2/version"
)

func (x *Material) getVersion(versionID string) *MaterialVersion {
	for i := range x.Versions {
		if x.Versions[i].VersionID == versionID {
			return x.Versions[i]
		}
	}

	return nil
}

func (x *Material) GetID() string {
	return x.Id
}

func (x *Material) GetTypeID() string {
	return x.Type
}

func (x *Material) SetTypeID(v string) {
	x.Type = v
}

func (x *Material) SetID(v string) {
	x.Id = v
}

func (x *Material) HasLanguage(v string) bool {
	for _, ver := range x.Versions {
		for _, local := range ver.Localize {
			if local.ClientLocale.Selected == nil {
				continue
			}
			for _, lang := range local.ClientLocale.Selected {
				if lang == v {
					return true
				}
			}
		}
	}
	return false
}

// ToClientVersion
func (x *ClientVersion) ToClientVersion() (*version.ClientVersion, error) {
	uv := make([]version.SemVer, 0)
	for _, cv := range x.Unsupported {
		t, err := version.Parse(cv)
		if err != nil {
			return nil, err
		}
		uv = append(uv, t)
	}
	var err error
	var min, max version.SemVer
	if x.Min != "" {
		min, err = version.Parse(x.Min)
		if err != nil {
			msg := fmt.Sprintf("parse version min error, message=%s", err.Error())

			return nil, ierr.InvalidArgument(msg, msg)
		}
	}

	if x.Max != "" {
		max, err = version.Parse(x.Max)
		if err != nil {
			msg := fmt.Sprintf("parse version min error, message=%s", err.Error())

			return nil, ierr.InvalidArgument(msg, msg)
		}
	}

	return version.NewClientVersion(min, max, uv), nil
}

func (x *MaterialVersion) AppendLocalize(v *fieldvalue.Localize) {
	mtVersionLocker.Lock()
	defer mtVersionLocker.Unlock()
	x.Localize = append(x.Localize, v)
}
