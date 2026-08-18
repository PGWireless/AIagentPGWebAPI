package api

import (
	"sync"

	"github.com/pinguo-icc/go-base/v2/ierr"

	"github.com/pinguo-icc/operational-materials-v2-svc/internal/infrastructure/dao"
)

var mtVersionLocker = sync.Mutex{}

var MaterialStatusEnum = dao.MaterialStatusEnum

// var PlatformEnum = data.PlatformEnum
// var FieldTypeEnum = data.FieldTypeEnum
var ExactMatchFieldValueTypeEnum = dao.ExactMatchFieldValueTypeEnum

var MaterialSearchIsVIPEnum = dao.MaterialSearchIsVIPEnum
var EnumValueTypeEnum = struct {
	String  int32
	Integer int32
}{
	0,
	1,
}

type IEntityWithCustomFields interface {
	GetCustomAttributes() []*CustomAttribute
	GetSystemAttributes() []*CustomAttribute
	GetTypeID() string
	GetID() string
	AddSystemAttribute(attr *CustomAttribute)
	AddCustomAttribute(attr *CustomAttribute)
	SetTypeID(v string)
	SetID(v string)
}

type IFile interface {
	GetUri() string
	SetUrl(v string)
	GetUrl() string
	SetPath(v string)
	GetPath() string
	GetIsPrivate() bool
}

func (m *Material) GetVersion(versionID string) (*MaterialVersion, error) {
	versions := m.GetVersions()
	if len(versions) == 0 {

		return nil, ierr.InvalidArgument("no versions can be select")
	}

	if versionID == "" {
		return versions[0], nil
	}

	for _, v := range versions {
		if v.VersionID == versionID {
			return v, nil
		}
	}

	return versions[0], nil
}

func (m *Category) GetVersion(versionID string) (*CategoryVersion, error) {
	versions := m.GetVersions()
	if len(versions) == 0 {
		return nil, ierr.InvalidArgument("no versions can be select", "no versions can be select")
	}

	if versionID == "" {
		return versions[0], nil
	}

	for _, v := range versions {
		if v.VersionID == versionID {
			return v, nil
		}
	}

	return versions[0], nil
}
