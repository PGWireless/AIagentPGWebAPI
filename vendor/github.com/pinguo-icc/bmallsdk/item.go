package bmallsdk

import (
	"fmt"
	"github.com/pinguo-icc/go-lib/v2/dao"
	"net/url"
	"strings"
)

func NewItemSearchOptions() *ItemSearchOptions {
	return &ItemSearchOptions{}
}

type ItemSearchOptions struct {
	Scope    string
	Type     string
	IDs      []string
	Page     int
	PageSize int
	Status   *string // online | offline
	isVIP    []int
	Name     *string
}

type ItemType string

func (s *ItemSearchOptions) SetVIP(v []int) *ItemSearchOptions {
	s.isVIP = v
	return s
}
func (s *ItemSearchOptions) SetName(v string) *ItemSearchOptions {
	s.Name = &v
	return s
}
func (s *ItemSearchOptions) SetStatus(v string) *ItemSearchOptions {
	if v == "" {
		s.Status = nil
	} else {
		s.Status = &v
	}
	return s
}
func (s *ItemSearchOptions) SetPageSize(v int) *ItemSearchOptions {
	s.PageSize = v
	return s
}
func (s *ItemSearchOptions) SetPage(v int) *ItemSearchOptions {
	s.Page = v
	return s
}
func (s *ItemSearchOptions) SetScope(v string) *ItemSearchOptions {
	s.Scope = v
	return s
}

func (s *ItemSearchOptions) SetIDs(v []string) *ItemSearchOptions {
	s.IDs = v
	return s
}

func (s *ItemSearchOptions) SetType(v string) *ItemSearchOptions {
	s.Type = v
	return s
}

func (s *ItemSearchOptions) UrlValues() url.Values {
	u := &url.Values{}
	u.Set("appName", s.Scope)
	u.Set("type", s.Type)
	if s.Page == 0 {
		s.Page = 1
	}
	u.Set("page", fmt.Sprintf("%v", s.Page))
	if s.PageSize <= 0 {
		s.PageSize = 20
	}
	u.Set("pageSize", fmt.Sprintf("%v", s.PageSize))
	if s.IDs != nil && len(s.IDs) > 0 {
		u.Set("ids", strings.Join(s.IDs, ","))
	}
	if s.Status != nil {
		switch *s.Status {
		case "online":
			u.Set("status", "4")
		case "offline":
			u.Set("status", "0,1,2,3,5,6")
		}
	}
	if s.isVIP != nil && len(s.isVIP) > 0 {
		tmp := make([]string, len(s.isVIP))
		for idx, v := range s.isVIP {
			tmp[idx] = fmt.Sprintf("%v", v)
		}
		u.Set("vip", strings.Join(tmp, ","))
	}
	if s.Name != nil && *s.Name != "" {
		u.Set("name", *s.Name)
	}
	return *u
}

type ItemSearchResult struct {
	*dao.Pagination
	Items []*Item
}

type Item struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Scope      string    `json:"appName"`
	Platform   Platforms `json:"platform"`
	Status     Number    `json:"status"`
	Type       ItemType  `json:"sub_type"`
	CreatedAt  Number    `json:"create_time"`
	UpdatedAt  Number    `json:"modify_time"`
	Icon       string    `json:"icon"`
	ZipUrl     string    `json:"zip_url"`
	ZipMD5     string    `json:"zip_md5"`
	DisplayUrl string    `json:"display_url"`
	DisplayMD5 string    `json:"display_md5"`
	Creator    string    `json:"create_user_name"`
	VIP        Number    `json:"vip"`
}

func (s *Item) StatusToOnlineOrOffline() string {
	if s.Status == 4 {
		return "online"
	}
	return "offline"
}
