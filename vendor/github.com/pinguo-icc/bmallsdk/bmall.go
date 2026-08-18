package bmallsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/pinguo-icc/go-lib/v2/dao"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

const (
	ResourceTypePackage = "package"
	ResourceTypeItem    = "item"
	VIPValueYes         = 1
	VIPValueFalse       = 0
)

type PackageType = Number

type Logger interface {
	Debugf(format string, args ...interface{})
}

type Config struct {
	Url    string
	AppKey string
	Debug  bool
}

type Client interface {
	ItemSearch(ctx context.Context, opts *ItemSearchOptions) (*ItemSearchResult, error)
	PackageSearch(ctx context.Context, opts *PackageSearchOptions) (*PackageSearchResult, error)
	TopicSearch(ctx context.Context, opts *TopicFindOptions) (*TopicResult, error)
	SceneBaseSearch(ctx context.Context, opts *SceneBaseSearchOptions) (*SceneBaseResult, error)
	SceneProductsSearch(ctx context.Context, opts *SceneFindOptions) (*SceneResult, error)
}

func NewClient(cfg *Config, log Logger) (Client, error) {
	if cfg.Url == "" {
		return nil, fmt.Errorf("the url of the bmall can not be null")
	}
	return &client{
		cfg:     cfg,
		hClient: &http.Client{},
		log:     log,
	}, nil
}

type client struct {
	cfg     *Config
	hClient *http.Client
	log     Logger
}

type SearchOptions interface {
	UrlValues() url.Values
}

func (s *client) doRequest(u string, method string, opts SearchOptions) ([]byte, error) {
	data := opts.UrlValues().Encode()
	if method == http.MethodGet {
		u += "?" + data
		data = ""
	}
	req, err := http.NewRequest(method, u, bytes.NewReader([]byte(data)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("APP-KEY", s.cfg.AppKey)
	rsp, err := s.hClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer rsp.Body.Close()
	body, err := io.ReadAll(rsp.Body)
	if s.cfg.Debug && s.log != nil {
		s.log.Debugf("Query: %s", data)
		s.log.Debugf("URL: %s", u)
		s.log.Debugf("Body: %s", string(body))
	}
	if err != nil {
		return nil, err
	}
	return body, nil
}

func (s *client) TopicSearch(ctx context.Context, opts *TopicFindOptions) (*TopicResult, error) {
	u := fmt.Sprintf("%s/topic/search", s.cfg.Url)
	body, err := s.doRequest(u, http.MethodGet, opts)
	if err != nil {
		return nil, err
	}
	var rsp struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Data    struct {
			Items      []*Topic `json:"items"`
			Pagination struct {
				CurrentPage Number `json:"page"`
				PageSize    Number `json:"pageSize"`
				TotalPage   Number `json:"totalPage"`
				Total       Number `json:"total"`
			} `json:"pageInfo"`
		} `json:"data"`
	}
	err = json.Unmarshal(body, &rsp)
	if err != nil {
		return nil, fmt.Errorf("topic search json unmarshal error %w", err)
	}
	if rsp.Status != http.StatusOK {
		return nil, fmt.Errorf("topic search response error %s", rsp.Message)
	}
	rsp2 := &TopicResult{
		dao.NewPagination(),
		make([]*Topic, 0),
	}
	rsp2.Items = rsp.Data.Items
	rsp2.SetPage(rsp.Data.Pagination.TotalPage.Int32())
	rsp2.SetPageSize(rsp.Data.Pagination.PageSize.Int32())
	rsp2.SetTotal(rsp.Data.Pagination.Total.Int32())
	return rsp2, nil
}

func (s *client) SceneBaseSearch(ctx context.Context, opts *SceneBaseSearchOptions) (*SceneBaseResult, error) {
	u := fmt.Sprintf("%s/scene/search", s.cfg.Url)
	body, err := s.doRequest(u, http.MethodGet, opts)
	if err != nil {
		return nil, fmt.Errorf("scene base search request error %w", err)
	}
	var rsp struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Data    struct {
			Items      []*SceneBase `json:"items"`
			Pagination struct {
				CurrentPage Number `json:"page"`
				PageSize    Number `json:"pageSize"`
				TotalPage   Number `json:"totalPage"`
				Total       Number `json:"total"`
			} `json:"pageInfo"`
		} `json:"data"`
	}
	err = json.Unmarshal(body, &rsp)
	if err != nil {
		return nil, fmt.Errorf("scene base search json unmarshal error %w", err)
	}
	if rsp.Status != http.StatusOK {
		return nil, fmt.Errorf(rsp.Message)
	}
	rsp2 := &SceneBaseResult{
		dao.NewPagination(),
		make([]*SceneBase, 0),
	}
	rsp2.Items = rsp.Data.Items
	rsp2.SetPage(rsp.Data.Pagination.TotalPage.Int32())
	rsp2.SetPageSize(rsp.Data.Pagination.PageSize.Int32())
	rsp2.SetTotal(rsp.Data.Pagination.Total.Int32())
	return rsp2, nil
}

func (s *client) SceneProductsSearch(ctx context.Context, opts *SceneFindOptions) (*SceneResult, error) {
	u := fmt.Sprintf("%s/scene/products", s.cfg.Url)
	body, err := s.doRequest(u, http.MethodGet, opts)
	if err != nil {
		return nil, err
	}
	var rsp struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Data    struct {
			Items      []*Scene `json:"items"`
			Pagination struct {
				CurrentPage Number `json:"page"`
				PageSize    Number `json:"pageSize"`
				TotalPage   Number `json:"totalPage"`
				Total       Number `json:"total"`
			} `json:"pageInfo"`
		} `json:"data"`
	}
	err = json.Unmarshal(body, &rsp)
	if err != nil {
		return nil, err
	}
	if rsp.Status != http.StatusOK {
		return nil, fmt.Errorf(rsp.Message)
	}
	rsp2 := &SceneResult{
		dao.NewPagination(),
		make([]*Scene, 0),
	}
	rsp2.Items = rsp.Data.Items
	rsp2.SetPage(rsp.Data.Pagination.TotalPage.Int32())
	rsp2.SetPageSize(rsp.Data.Pagination.PageSize.Int32())
	rsp2.SetTotal(rsp.Data.Pagination.Total.Int32())
	return rsp2, nil
}

func (s *client) getItemsByIds(ctx context.Context, one2oneMatchedItemIds []string) <-chan *Item {
	var wg sync.WaitGroup
	offset := 0
	pageSize := 200
	maxCon := make(chan struct{}, 5)
	itemChan := make(chan *Item, 100)
	itemCount := len(one2oneMatchedItemIds)
	loadItems := func(itemIds []string) error {
		defer func() {
			<-maxCon
			wg.Done()
		}()
		itemSearchOpts := NewItemSearchOptions().SetIDs(one2oneMatchedItemIds)
		itemRsp, err := s.ItemSearch(ctx, itemSearchOpts)
		if err != nil {
			if s.cfg.Debug && s.log != nil {
				s.log.Debugf("get items by id error %w", err)
			}
			return err
		}
		for _, item := range itemRsp.Items {
			itemChan <- item
		}
		return nil
	}
	query := func() {
		for {
			if offset > itemCount {
				break
			}
			wg.Add(1)
			maxCon <- struct{}{}
			end := offset + pageSize
			if end >= itemCount {
				end = itemCount
			}
			go loadItems(one2oneMatchedItemIds[offset:end])
			offset += pageSize
		}
		wg.Wait()
		timeout := time.After(time.Second * 30)
		for {
			if len(itemChan) == 0 {
				close(itemChan)
				return
			}
			select {
			case <-timeout:
				close(itemChan)
				return
			default:
				time.Sleep(time.Second)
			}
		}
	}
	go query()
	return itemChan
}

func (s *client) PackageSearch(ctx context.Context, opts *PackageSearchOptions) (*PackageSearchResult, error) {
	u := fmt.Sprintf("%s/package/search", s.cfg.Url)
	body, err := s.doRequest(u, http.MethodGet, opts)
	if err != nil {
		return nil, err
	}
	var rsp struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Data    struct {
			Items      []*Package       `json:"items"`
			Children   map[string]*Item `json:"children"`
			Pagination struct {
				CurrentPage Number `json:"page"`
				PageSize    Number `json:"pageSize"`
				TotalPage   Number `json:"totalPage"`
				Total       Number `json:"total"`
			} `json:"pageInfo"`
		} `json:"data"`
	}
	err = json.Unmarshal(body, &rsp)
	if err != nil {
		return nil, fmt.Errorf("bmallsdk unmarshal package body failed, %w", err)
	}
	if rsp.Status != http.StatusOK {
		return nil, fmt.Errorf(rsp.Message)
	}
	rsp2 := &PackageSearchResult{
		dao.NewPagination(),
		rsp.Data.Items,
		rsp.Data.Children,
	}
	one2oneMatchedItemIds := make([]string, 0)
	one2oneMatchedPackages := make([]*Package, 0)
	for _, p := range rsp2.Items {
		if p.IsOnePackageMatchToOneItem() {
			one2oneMatchedItemIds = append(one2oneMatchedItemIds, p.ItemIDs...)
			one2oneMatchedPackages = append(one2oneMatchedPackages, p)
		}
	}

	if itemCount := len(one2oneMatchedItemIds); itemCount > 0 {
		items := make(map[string]*Item)
		for item := range s.getItemsByIds(ctx, one2oneMatchedItemIds) {
			items[item.ID] = item
		}
		for _, p := range one2oneMatchedPackages {
			packageItems := make(map[string]*Item, 0)
			for _, itemId := range p.ItemIDs {
				if v, ok := items[itemId]; ok {
					packageItems[v.ID] = v
				}
			}
			p.Items = packageItems
		}
	}
	rsp2.SetPage(rsp.Data.Pagination.TotalPage.Int32())
	rsp2.SetPageSize(rsp.Data.Pagination.PageSize.Int32())
	rsp2.SetTotal(rsp.Data.Pagination.Total.Int32())
	return rsp2, nil
}

func (s *client) ItemSearch(ctx context.Context, opts *ItemSearchOptions) (*ItemSearchResult, error) {
	u := fmt.Sprintf("%s/item/search", s.cfg.Url)
	body, err := s.doRequest(u, http.MethodGet, opts)
	if err != nil {
		return nil, err
	}
	var rsp struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
		Data    struct {
			Items      []*Item `json:"items"`
			Pagination struct {
				CurrentPage Number `json:"page"`
				PageSize    Number `json:"pageSize"`
				TotalPage   Number `json:"totalPage"`
				Total       Number `json:"total"`
			} `json:"pageInfo"`
		} `json:"data"`
	}
	err = json.Unmarshal(body, &rsp)
	if err != nil {
		return nil, err
	}
	if rsp.Status != http.StatusOK {
		return nil, fmt.Errorf(rsp.Message)
	}
	rsp2 := &ItemSearchResult{
		dao.NewPagination(),
		rsp.Data.Items,
	}
	rsp2.SetPage(rsp.Data.Pagination.TotalPage.Int32())
	rsp2.SetPageSize(rsp.Data.Pagination.PageSize.Int32())
	rsp2.SetTotal(rsp.Data.Pagination.Total.Int32())
	return rsp2, nil
}
