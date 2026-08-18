package mongo

import (
	"context"
	"math"

	"github.com/pinguo-icc/kratos-library/v2/api/pagination"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// SearchForm 用于分页搜索的查询条件、分页配置、查询选项
type SearchForm interface {
	// 返回查询条件
	Cond() (interface{}, error)

	// 返回排序、索引等查询选项
	// 用于分页的 skip, limit 不必在此配置
	Options() *options.FindOptions

	// 返回分页查询配置
	// 当第二个参数为 false 时，不分页
	Pageable() (*Page, bool)
}

// Searchable 具备分页搜索能力的数据库查询
type Searchable interface {
	Search(context.Context, SearchForm, interface{}) (*PageCount, error)
}

type SearchOnlyable interface {
	SearchOnly(context.Context, SearchForm, interface{}) error
}

// NewSearchable new Searcable
func NewSearchable(coll *mongo.Collection) Searchable {
	return &collSearch{coll: coll}
}

// NewSearchOnlyable new SearchOnlyable
func NewSearchOnlyable(coll *mongo.Collection) SearchOnlyable {
	return &collSearch{coll: coll}
}

type collSearch struct {
	coll *mongo.Collection
}

func (cs *collSearch) Search(ctx context.Context, form SearchForm, out interface{}) (*PageCount, error) {
	return Search(ctx, cs.coll, form, out)
}

func (cs *collSearch) SearchOnly(ctx context.Context, form SearchForm, out interface{}) error {
	return SearchOnly(ctx, cs.coll, form, out)
}

// Page 页码及分页大小
// page, pageSize 小于或等于0时，查询不分页
type Page struct {
	Page     int `bson:"-"`
	PageSize int `bson:"-"`
}

func (p Page) Pageable() (*Page, bool) {
	if p.Page <= 0 || p.PageSize <= 0 {
		return nil, false
	}

	return &p, true
}

func (p Page) options() *options.FindOptions {
	if i, ok := p.Pageable(); ok {
		return options.Find().SetSkip((int64(i.Page) - 1) * int64(p.PageSize)).SetLimit(int64(i.PageSize))
	}

	return nil
}

// PageCount 分页查询配置及数据库记录数
type PageCount struct {
	Page
	Count     int64
	TotalPage int64
}

func (pc PageCount) ToPagination() *pagination.Pagination {
	return &pagination.Pagination{
		Page:      int32(pc.Page.Page),
		PageSize:  int32(pc.PageSize),
		Count:     int32(pc.Count),
		TotalPage: int32(pc.TotalPage),
	}
}

// Search 数据库查询
// 当查询查询存在分页信息时执行分页查询，并返回数据库分页信息
func Search(ctx context.Context, coll *mongo.Collection, s SearchForm, out interface{}) (*PageCount, error) {
	cond, err := s.Cond()
	if err != nil {
		return nil, err
	}

	page, ok := s.Pageable()
	if !ok {
		cur, err := coll.Find(ctx, cond, s.Options())
		if err != nil {
			return nil, err
		}

		err = cur.All(ctx, out)
		return nil, err
	}

	count, err := coll.CountDocuments(ctx, cond)
	if err != nil {
		return nil, err
	}

	cur, err := coll.Find(ctx, cond, page.options(), s.Options())
	if err != nil {
		return nil, err
	}

	if err := cur.All(ctx, out); err != nil {
		return nil, err
	}

	pc := &PageCount{
		Page:      *page,
		Count:     count,
		TotalPage: int64(math.Ceil(float64(count) / float64(page.PageSize))),
	}

	return pc, nil
}

// SearchOnly 数据库查询
// 如果查询不带分页信息，则默认查询第[DefaultPage]页[DefaultPageSize]条记录
// 分页大小不能超过[MaxPageSize]条,否则报错
func SearchOnly(ctx context.Context, coll *mongo.Collection, s SearchForm, out interface{}) error {
	cond, err := s.Cond()
	if err != nil {
		return err
	}

	page, ok := s.Pageable()
	if !ok {
		page = &Page{
			Page:     DefaultPage,
			PageSize: DefaultPageSize,
		}
	}
	if page.PageSize > MaxPageSize {
		return ErrPageSizeOverLimit
	}

	cur, err := coll.Find(ctx, cond, page.options(), s.Options())
	if err != nil {
		return err
	}

	err = cur.All(ctx, out)
	return err
}
