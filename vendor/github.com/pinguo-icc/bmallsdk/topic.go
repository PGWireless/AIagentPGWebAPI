package bmallsdk

import (
	"github.com/pinguo-icc/go-lib/v2/dao"
	"net/url"
	"strings"
)

var _ SearchOptions = &TopicFindOptions{}

type TopicExtInfoField struct {
	Name string `json:"name"`
}

type TopicResult struct {
	*dao.Pagination
	Items []*Topic
}

type TopicExtInfo struct {
	Default TopicExtInfoField `json:"default"`
	CN      TopicExtInfoField `json:"zh_cn"`
}

type TopicExt struct {
	ID           string       `json:"id"`
	TopicID      string       `json:"topic_id"`
	TopicInfo    TopicExtInfo `json:"topic_info"`
	BgPic        string       `json:"bg_pic"`
	CoverPic     string       `json:"cover_pic"`
	ProductIDs   []string     `json:"pid_arr"`
	ProductNames []string     `json:"pid_info"`
}
type Topic struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Scope         string   `json:"appName"`
	CreatedAt     Number   `json:"create_time"`
	Languages     []string `json:"languages"`
	Display       Number   `json:"display"`
	StartedAt     Number   `json:"onsale_time"`
	EndedAt       Number   `json:"off_time"`
	Priority      Number   `json:"priority"`
	SceneID       string   `json:"scene_id"`
	ScenePosition Number   `json:"scene_position"`
	Status        Number   `json:"status"`
	VersionStart  Number   `json:"support_version_start"`
	VersionEnd    Number   `json:"support_version_end"`
	Type          Number   `json:"type"`
	UnlockType    Number   `json:"unlock_type"`
	UpdatedAt     Number   `json:"update_time"`
	Version       Number   `json:"version"`
	ExtInfo       TopicExt `json:"topic_ext"`
}

func NewTopicFindOptions() *TopicFindOptions {
	return &TopicFindOptions{}
}

type TopicFindOptions struct {
	Scope *string
	Type  *string
	IDs   []string
}

func (s *TopicFindOptions) UrlValues() url.Values {
	u := &url.Values{}
	if s.Scope != nil {
		u.Set("appName", *s.Scope)
	}
	if s.Type != nil {
		u.Set("type", *s.Type)
	}
	if s.IDs != nil {
		u.Set("ids", strings.Join(s.IDs, ","))
	}
	return *u
}

func (s *TopicFindOptions) SetScope(v string) *TopicFindOptions {
	if v != "" {
		s.Scope = &v
	} else {
		s.Scope = nil
	}
	return s
}

func (s *TopicFindOptions) SetType(v string) *TopicFindOptions {
	if v != "" {
		s.Type = &v
	} else {
		s.Type = nil
	}
	return s
}
func (s *TopicFindOptions) SetIDs(v []string) *TopicFindOptions {
	if v != nil && len(v) > 0 {
		s.IDs = v
	} else {
		s.IDs = nil
	}
	return s
}
