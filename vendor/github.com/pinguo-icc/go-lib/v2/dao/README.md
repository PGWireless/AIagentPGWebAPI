# DAO

* 数据接口 Data
```go
type Data interface {
	IsNew() bool
	GetID() interface{}
	SetID(v interface{})
	String() string
}
```

* 实体接口 Entity
```go
type Entity interface {
	GetData() Data
	SetData(v Data)
}
```

* DAO 基础接口

```go
type DAO interface {
	Insert(entity Data, opts InsertOptions) (id interface{}, err error)
	Update(id interface{}, data Data, opts UpdateOptions) error
	Find(data interface{}, opts FindOptions) error
	Count(opts FindOptions) (int64, error)
	Delete(id interface{}, opts DeleteOptions) error
	FindOne(id interface{}, data Data, opts FindOptions) error
	BeginTransaction(ctx context.Context, tx TxOptions) (interface{}, error)  // 目前没使用SQL, Mongodb中事务需求弱, 暂定
}
```

## DAO 使用示例

#### ElasticSearch 使用示例

##### ElasticSearch Client 配置
```go
type ElasticSearchConfig struct {
	Addresses   []string
	Sniff       bool
	HealthCheck bool
	Username    string
	Password    string
}
```
##### ElasticSearch Client 工厂
```go
NewElasticClient(cfg *ElasticSearchConfig)
```

##### ES DAO
```go
// 定义数据
type OperationPool struct {
	Id         string              `json:"id"`
	PoolId     string              `json:"poolId"`
	JSONClass  string              `json:"jsonClass"`
	createdAt  time.Time           `json:"createdAt"`
}

func (s *OperationPool) IsNew() bool {
	return s.Id == ""
}

func (s *OperationPool) GetID() interface{} {
	return s.Id
}

func (s *OperationPool) SetID(v interface{}) {
	s.Id = fmt.Sprintf("%v", v)
}

func (s *OperationPool) String() string {
	return s.Id
}

// 定义DAO
type OperationPoolDAO interface {
	dao.ElasticSearchDAO
	// 可添加新的自定义方法到这
}

// 添加工厂函数
func NewOperationPool(client *elastic.Client, log logger.Logger) OperationPoolDAO {
	d := &scheduleFileDAO{
		dao.NewElasticSearchDAO(client, dao.ElasticSearchOptions{
			IndexName: "salad_operation_pool", // 索引名
			Mapping: `{
		"mappings":{
			"properties":{
				"poolId":{
					"type":"keyword"
				},
				"createdAt":{
          			"type": "date"
				}
			}
		}
	}`, // ES mapping
		}, log),
	}
	return d
}
```

##### ES Repository 实例
```go
type operationPoolRepository struct {
	dao          data.OperationPoolDAO
	logger       logger.Logger
}

func NewOperationPoolRepository(dao data.OperationPoolDAO, log logger.Logger) OperationPoolRepository {
	return &operationPoolRepository{
		dao:          dao,
		logger:       log,
	}
}
```

#### Mongodb 使用示例

##### Mongodb 配置
```go
type MongodbConfig struct {
	DSN      string
	Database string
}
```

##### Mongodb Client 及 Database 工厂
```go
func NewMongodbDatabase(cfg *MongodbConfig) *mongo.Database {
	client := NewMongodbClient(cfg)
	return client.Database(cfg.Database)
}

func NewMongodbClient(cfg *MongodbConfig) *mongo.Client {
	opts := options.Client().ApplyURI(cfg.DSN)
	c, err := mongo.Connect(context.Background(), opts)
	if err != nil {
		panic(err)
	}
	return c
}
```

##### Mongodb DAO
```go
// 定义Coupon数据
type Coupon struct {
	ID                 primitive.ObjectID        `bson:"_id"`
	Title              string                    `bson:"title"`              // 标题, 主要用于一码多用时
	Code               string                    `bson:"code"`               // 码
	DeviceId           string       `bson:"deviceId"`           // 给指定用户添加的优惠码
	UserId             string       `bson:"userId"`             // 给指定用户添加的优惠码
	Platform           []string     `bson:"platform"`           // 平台
	AppName            string       `bson:"appName"`            // 应用appName
	UsageMax           int          `bson:"usageMax"`           // 最多可使用多少次
	UsageNumber        int          `bson:"usageNumber"`        // 已经使用了多少次
	Status             string       `bson:"status"`             // 状态
	MutualExclusionKey []string     `bson:"mutualExclusionKey"` // 组内互斥, 只能使用一次
	Channel            string       `bson:"channel"`            // 渠道, c360使用
	Nickname           string       `bson:"nickname"`           // inface 达人
	StartedAt          time.Time    `bson:"startedAt"`          // 生效开始时间
	ExpiredAt          time.Time    `bson:"expiredAt"`          // 结束时间
	CreatedAt          time.Time    `bson:"createdAt"`
	UpdatedAt          time.Time    `bson:"updatedAt"`
}

func (s *Coupon) IsNew() bool {
	return s.ID.IsZero() || s.ID.Hex() == ""
}

func (s *Coupon) GetID() interface{} {
	return s.ID
}

func (s *Coupon) SetID(v interface{}) {
	s.ID = v.(primitive.ObjectID)
}

func (s *Coupon) String() string {
	return s.ID.Hex()
}

// 定义Coupon DAO 接口
type CouponDAO interface {
	dao.MongodbDAO
	// 可添加新的自定义方法到这
}

// Coupon DAO 工厂
func NewCouponDAO(db *mongo.Database, log logger.Logger) CouponDAO {
	c := &couponDAO{
		dao.NewMongodbDAO(db, "coupon"),
	}
	c.init()
	return c
}

// Coupon DAO 实现
type couponDAO struct {
	dao.MongodbDAO
}

// 表索引初始化
func (s *couponDAO) init() {
	s.CreateIndex("code_appName", primitive.D{{"code", 1}, {"appName", 1}}, s.NewIndexOptions().SetUnique(true))
	s.CreateIndex("startedAt", primitive.D{{"startedAt", 1}}, s.NewIndexOptions())
	s.CreateIndex("expiredAt", primitive.D{{"expiredAt", 1}}, s.NewIndexOptions())
	s.CreateIndex("status", primitive.D{{"status", 1}}, s.NewIndexOptions())
	s.CreateIndex("platform", primitive.D{{"platform", 1}}, s.NewIndexOptions())
}
```

##### Mongodb Repository
```go
// Repositry 接口定义
type CouponRepository interface {
	Delete(id string) error
	Get(id string) (Coupon, error)
}

// Repository 工厂
func NewCouponRepository(dao data.CouponDAO, logger logger.Logger) CouponRepository {
	return &couponRepository{
		dao:        dao,
		logger:     logger,
	}
}

// Repository 实现
type couponRepository struct {
	dao        data.CouponDAO
	logger     logger.Logger
}

func (s *couponRepository) Delete(id string) error {
	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid coupon id '%s', error='%s'", id, err.Error())
	}
	coupon := &data.Coupon{}
	err = s.dao.FindOne(objId, coupon, nil)
	if err != nil {
		return err
	}
	coupon.Status = data.CouponStatusDeleted
	coupon.UpdatedAt = time.Now()
	return s.dao.Update(objId, coupon, nil)
}

func (s *couponRepository) Get(id string) (Coupon, error) {
	d := &data.Coupon{}
	objId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	err = s.dao.FindOne(objId, d, nil)
	if err != nil {
		return nil, err
	}
	cou := NewCoupon(s.logger, s)
	cou.SetData(d)
	return cou, nil
}
```

## 通用分页计算器 Pagination

```go
func NewPagination() *Pagination {
	p := &Pagination{}
	p.SetPage(1).SetPageSize(20).SetTotal(0)
	return p
}
```