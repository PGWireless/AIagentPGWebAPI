package dao

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/olivere/elastic/v7"
	"github.com/pinguo-icc/go-lib/v2/logger"
)

// es 索引
type ElasticSearchOptions struct {
	Mapping     string
	IndexName   string
	IDGenerator IDGenerator
}

type ElasticSearchDAO interface {
	DAO
	Client() *elastic.Client
	IndexName() string
}

// es配置
type ElasticSearchConfig struct {
	Addresses   []string
	Sniff       bool
	HealthCheck bool
	Username    string
	Password    string
}

func (s *ElasticSearchConfig) toOptions() []elastic.ClientOptionFunc {
	opts := make([]elastic.ClientOptionFunc, 0)

	opts = append(opts, elastic.SetSniff(s.Sniff))
	opts = append(opts, elastic.SetURL(s.Addresses...))
	opts = append(opts, elastic.SetHealthcheck(s.HealthCheck))
	opts = append(opts, elastic.SetSniff(s.Sniff))
	if s.Username != "" && s.Password != "" {
		opts = append(opts, elastic.SetBasicAuth(s.Username, s.Password))
	}
	return opts
}

// NewElasticClient es client
func NewElasticClient(cfg *ElasticSearchConfig) *elastic.Client {
	es, err := elastic.NewClient(cfg.toOptions()...)
	if err != nil {
		panic(err)
	}
	return es
}

func NewElasticSearchDAO(client *elastic.Client, options ElasticSearchOptions, log logger.Logger) ElasticSearchDAO {
	if log == nil {
		log = logger.Default()
	}
	e := &elasticsearch{
		client:  client,
		index:   options.IndexName,
		options: options,
		logger:  log,
	}
	e.init()
	return e
}

type elasticsearch struct {
	client  *elastic.Client
	index   string
	options ElasticSearchOptions
	logger  logger.Logger
}

func (s *elasticsearch) BeginTransaction(ctx context.Context, tx TxOptions) (interface{}, error) {
	return nil, fmt.Errorf("elasticsearch do not support transaction")
}

func (s *elasticsearch) IndexName() string {
	return s.index
}

func (s *elasticsearch) Client() *elastic.Client {
	return s.client
}

func (s *elasticsearch) init() {
	b, err := s.client.IndexExists(s.index).Do(context.Background())
	if err != nil {
		panic(err)
	}
	if !b {
		icr, err := s.client.CreateIndex(s.index).BodyString(s.options.Mapping).Do(context.Background())
		if err != nil {
			panic(err)
		}
		s.logger.Debugf("create new index '%s' succeed,%v", s.index, icr.Acknowledged)
	}
}

func (s *elasticsearch) Count(ctx context.Context, opts FindOptions) (int64, error) {
	o := opts.(FindOptions)
	filter, err := o.Filter()
	if err != nil {
		return 0, err
	}
	query := s.client.Search().
		Index(s.index).
		Query(filter.(elastic.Query))

	rs, err := query.Do(ctx)
	if err != nil {
		return 0, err
	}
	return rs.TotalHits(), nil
}

func (s *elasticsearch) Insert(ctx context.Context, entity Data, opts InsertOptions) (id interface{}, err error) {
	if !entity.IsNew() {
		return nil, fmt.Errorf("the entity already has id")
	}

	var idGenerator IDGenerator
	if s.options.IDGenerator != nil {
		idGenerator = s.options.IDGenerator
	}

	if opts != nil && opts.IDGenerator() != nil {
		idGenerator = opts.IDGenerator()
	}

	if idGenerator != nil {
		entity.SetID(idGenerator.Next())
	}

	js, err := json.Marshal(entity)
	if err != nil {
		return nil, err
	}

	q := s.client.Index().Index(s.index).BodyJson(string(js)).Refresh("true")
	if !entity.IsNew() {
		q.Id(fmt.Sprintf("%v", entity.GetID()))
	}
	rsp, err := q.Do(ctx)
	if err != nil {
		return nil, err
	}
	entity.SetID(rsp.Id)
	// if there is no id generator, we have to set the es id back to item
	if idGenerator == nil {
		s.Update(ctx, rsp.Id, entity, nil)
	}
	return rsp.Id, nil
}

func (s *elasticsearch) Update(ctx context.Context, id interface{}, data Data, opts UpdateOptions) error {
	s.logger.Debugf("update doc '%s'.'%s'", s.index, id)
	updateService := s.client.Update().
		Index(s.index).
		Id(fmt.Sprintf("%s", id)).
		Refresh("wait_for").
		Doc(data)

	_, err := updateService.Do(ctx)

	return err
}

func (s *elasticsearch) Find(ctx context.Context, data interface{}, opts FindOptions) error {
	rv := reflect.ValueOf(data)
	if rv.Type().Kind() != reflect.Ptr {
		return fmt.Errorf("elasticsearch find data should be pointer of struct or map for the index of '%s'", s.index)
	}
	rv = rv.Elem()
	if !rv.CanSet() {
		return fmt.Errorf("elasticsearch find data can not be set for index of '%s'", s.index)
	}

	o := opts.(FindOptions)
	filter, err := o.Filter()
	if err != nil {
		return err
	}
	query := s.client.Search().
		Index(s.index).
		Query(filter.(elastic.Query))

	if o.Pagination() != nil {
		query.Size(int(o.Pagination().GetPageSize())).
			From(int(o.Pagination().Offset()))
	}

	if o.Sorts() != nil {
		sorter := make([]elastic.Sorter, len(o.Sorts()))
		for idx, f := range o.Sorts() {
			st := elastic.NewFieldSort(f.Name)
			switch f.Direction {
			case SortFieldAsc:
				st.Asc()
			default:
				st.Desc()
			}
			sorter[idx] = st
		}
		query.SortBy(sorter...)
	}
	rs, err := query.Do(ctx)

	if err != nil {
		return err
	}

	if opts.Pagination() != nil {
		opts.Pagination().SetTotal(int32(rs.TotalHits())).SetSorts(o.Sorts())
	}

	isSlice := rv.Type().Kind() == reflect.Slice
	item := rv.Addr().Interface()
	if isSlice {
		item = reflect.New(rv.Type().Elem()).Interface()
	}

	if !isSlice && rs.Hits.TotalHits.Value == 0 {
		return nil
	}

	for _, it := range rs.Hits.Hits {
		if err := json.Unmarshal(it.Source, item); err != nil {
			return err
		}
		if !isSlice {
			rv.Set(reflect.ValueOf(item).Elem())
			return nil
		}
		rv.Set(reflect.Append(rv, reflect.ValueOf(item).Elem()))
		item = reflect.New(rv.Type().Elem()).Interface()
	}
	return nil
}

func (s *elasticsearch) Delete(ctx context.Context, id interface{}, opts DeleteOptions) error {
	_, err := s.client.Delete().
		Index(s.index).
		Id(fmt.Sprintf("%s", id)).
		Refresh("true").
		Do(ctx)
	if err != nil {
		return err
	}
	return nil
}

func (s *elasticsearch) FindOne(ctx context.Context, data Data, opts FindOptions) error {
	opts.Pagination().SetPage(1)
	return s.Find(ctx, data, opts)
}

func (s *elasticsearch) FindByID(ctx context.Context, id interface{}, data Data, opts FindOptions) error {
	rs, err := s.client.Get().
		Index(s.index).
		Id(fmt.Sprintf("%s", id)).
		Do(ctx)

	if err != nil {
		if !elastic.IsNotFound(err) {
			return err
		} else {
			return nil
		}
	}

	err = json.Unmarshal(rs.Source, data)
	data.SetID(rs.Id)

	return nil
}

// insertOptions

func NewElasticSearchInsertOptions(generator IDGenerator) InsertOptions {
	return &elasticSearchInsertOptions{
		generator: generator,
	}
}

type elasticSearchInsertOptions struct {
	generator IDGenerator
}

func (s *elasticSearchInsertOptions) SetTx(tx interface{}) {
	panic("implement me")
}

func (s *elasticSearchInsertOptions) Tx() interface{} {
	panic("implement me")
}

func (s *elasticSearchInsertOptions) Options() (interface{}, error) {
	return nil, nil
}

func (s *elasticSearchInsertOptions) IDGenerator() IDGenerator {
	return s.generator
}
