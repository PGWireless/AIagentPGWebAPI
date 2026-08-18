package bmallsdk

import (
	"github.com/pinguo-icc/go-lib/v2/dao"
	"net/url"
	"strings"
)

var _ SearchOptions = &SceneBaseSearchOptions{}
var _ SearchOptions = &SceneFindOptions{}

type SceneBaseResult struct {
	*dao.Pagination
	Items []*SceneBase
}

type SceneResult struct {
	*dao.Pagination
	Items []*Scene
}

type Scene struct {
	ID         string   `json:"id"`
	Scope      string   `json:"appName"`
	CreatedAt  Number   `json:"create_time"`
	Display    Number   `json:"display"`
	Languages  []string `json:"languages"`
	Platform   string   `json:"platform"`
	ProductIDs []string `json:"product_ids"`
	SceneID    string   `json:"scene_id"`
	UpdatedAt  Number   `json:"update_time"`
	Version    Number   `json:"version"`
}

func NewSceneFindOptions() *SceneFindOptions {
	return &SceneFindOptions{}
}

type SceneFindOptions struct {
	SceneID *string
}

func (s *SceneFindOptions) SetSceneID(v string) *SceneFindOptions {
	if v != "" {
		s.SceneID = &v
	} else {
		s.SceneID = nil
	}
	return s
}

func (s *SceneFindOptions) UrlValues() url.Values {
	u := &url.Values{}
	if s.SceneID != nil {
		u.Set("sceneId", *s.SceneID)
	}
	return *u
}

type SceneBase struct {
	ID         string   `json:"id"`
	Scope      string   `json:"appName"`
	CreatedAt  Number   `json:"create_time"`
	Languages  []string `json:"languages"`
	LocaleInfo string   `json:"locale_info"`
	Name       string   `json:"name"`
	Platform   string   `json:"platform"`
	Priority   Number   `json:"priority"`
	UpdatedAt  Number   `json:"update_time"`
	Group      string   `json:"group"`
}

func (s *SceneBase) GetGroup() string {
	if s.Group == "" {
		return "none"
	}
	return s.Group
}

func NewSceneBaseSearchOptions() *SceneBaseSearchOptions {
	return &SceneBaseSearchOptions{}
}

type SceneBaseSearchOptions struct {
	Scope *string
	Group *string
	IDs   []string
}

func (s *SceneBaseSearchOptions) SetIDs(v []string) *SceneBaseSearchOptions {
	if v == nil || len(v) == 0 {
		s.IDs = nil
	} else {
		s.IDs = v
	}
	return s
}

func (s *SceneBaseSearchOptions) UrlValues() url.Values {
	u := &url.Values{}
	if s.Scope != nil {
		u.Set("appName", *s.Scope)
	}
	if s.Group != nil {
		u.Set("group", *s.Group)
	} else {
		u.Set("group", "")
	}
	if s.IDs != nil {
		u.Set("ids", strings.Join(s.IDs, ","))
	}
	return *u
}

func (s *SceneBaseSearchOptions) SetScope(v string) *SceneBaseSearchOptions {
	if v != "" {
		s.Scope = &v
	} else {
		s.Scope = nil
	}
	return s
}
func (s *SceneBaseSearchOptions) SetGroup(v string) *SceneBaseSearchOptions {
	if v != "" {
		s.Group = &v
	} else {
		s.Group = nil
	}
	return s
}
