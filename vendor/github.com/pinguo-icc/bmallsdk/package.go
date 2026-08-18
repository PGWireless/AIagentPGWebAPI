package bmallsdk

import (
	"fmt"
	"github.com/pinguo-icc/go-lib/v2/dao"
	"net/url"
	"strings"
)

type Package struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	Scope           string           `json:"appName"`
	Platform        string           `json:"platform"`
	Status          Number           `json:"status"`
	Type            Number           `json:"type"`
	CreatedAt       Number           `json:"create_time"`
	UpdatedAt       Number           `json:"update_time"`
	OnlineStartedAt Number           `json:"onsale_time"`
	OnlineEndedAt   Number           `json:"off_time"`
	ItemIDs         []string         `json:"item_id_arr"`
	Items           map[string]*Item `json:"item"` // 当包与item是一对一的时候,会同时把item数据也查询上
	Vip             Number           `json:"vip"`
}

func (s *Package) IsOnePackageMatchToOneItem() bool {
	for _, opt := range GetPackageOptionsByAppName(s.Scope) {
		if int(opt.PackageType) == s.Type.Int() {
			return opt.IsOnePackageMatchToOneItem
		}
	}
	return false
}

func (s *Package) StatusToOnlineOrOffline() string {
	if s.Status == 2 {
		return "online"
	}
	return "offline"
}

type PackageSearchOptions struct {
	Type      PackageType
	Name      string
	VIP       []int
	Page      int
	PageSize  int
	Platform  string
	Scope     string `json:"scope"`
	IDs       []string
	Status    *string // online|offline
	WithItems *bool   // 是否返回items
}

func (s *PackageSearchOptions) SetStatus(v string) *PackageSearchOptions {
	if v == "" {
		s.Status = nil
	} else {
		s.Status = &v
	}
	return s
}

func (s *PackageSearchOptions) SetIDs(v []string) *PackageSearchOptions {
	s.IDs = v
	return s
}

func (s *PackageSearchOptions) SetScope(v string) *PackageSearchOptions {
	s.Scope = v
	return s
}
func (s *PackageSearchOptions) SetVIP(v []int) *PackageSearchOptions {
	s.VIP = v
	return s
}

func (s *PackageSearchOptions) SetType(v PackageType) *PackageSearchOptions {
	s.Type = v
	return s
}

func (s *PackageSearchOptions) SetPageSize(v int) *PackageSearchOptions {
	s.PageSize = v
	return s
}

func (s *PackageSearchOptions) SetPage(v int) *PackageSearchOptions {
	s.Page = v
	return s
}

func (s *PackageSearchOptions) SetName(v string) *PackageSearchOptions {
	s.Name = v
	return s
}

func (s *PackageSearchOptions) SetPlatform(v string) *PackageSearchOptions {
	s.Platform = v
	return s
}

func (s *PackageSearchOptions) SetWithItem(v bool) *PackageSearchOptions {
	s.WithItems = &v
	return s
}

func (s *PackageSearchOptions) UrlValues() url.Values {
	v := &url.Values{}
	v.Set("type", fmt.Sprintf("%v", s.Type))

	if s.Page == 0 {
		s.Page = 1
	}
	if s.Platform != "" {
		v.Set("platform", s.Platform)
	}
	if s.Name != "" {
		v.Set("name", s.Name)
	}
	if s.VIP != nil && len(s.VIP) > 0 {
		tmp := make([]string, len(s.VIP))
		for idx, v := range s.VIP {
			tmp[idx] = fmt.Sprintf("%v", v)
		}
		v.Set("vip", strings.Join(tmp, ","))
	}
	v.Set("appName", s.Scope)
	v.Set("page", fmt.Sprintf("%v", s.Page))
	if s.PageSize <= 0 {
		s.PageSize = 20
	}
	v.Set("pageSize", fmt.Sprintf("%v", s.PageSize))
	if s.IDs != nil && len(s.IDs) > 0 {
		v.Set("ids", strings.Join(s.IDs, ","))
	}
	if s.Status != nil {
		switch *s.Status {
		case "online":
			v.Set("status", "2")
		case "offline":
			v.Set("status", "0,1,3,4,5,6")
		}
	}
	if s.WithItems != nil {
		if *s.WithItems {
			v.Set("withChildren", "1")

		} else {
			v.Set("withChildren", "0")
		}
	}
	return *v
}

func NewPackageSearchOptions() *PackageSearchOptions {
	return &PackageSearchOptions{}
}

type PackageSearchResult struct {
	*dao.Pagination
	Items    []*Package
	Children map[string]*Item
}
