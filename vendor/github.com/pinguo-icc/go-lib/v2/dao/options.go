package dao

// TxOptions 后期备用, 目前ES不支持事务, Mongodb对事务需求基本没有
type TxOptions interface {
}

// TransactionOptions 事务Options
type TransactionOptions interface {
	SetTx(tx interface{})
	Tx() interface{}
}

// NoopTransactionOptions 事务option默认实现
type NoopTransactionOptions struct {
	tx interface{}
}

func (s *NoopTransactionOptions) SetTx(v interface{}) {
	s.tx = v
}

func (s *NoopTransactionOptions) Tx() interface{} {
	return s.tx
}

// FindOptions 查询Options
type FindOptions interface {
	TransactionOptions
	// Filter 构造过滤条件及过滤参数
	Filter() (interface{}, error)
	// Options 查询时其它可能需要的DB相关的option
	Options() (interface{}, error)

	// Pagination 分页设置
	Pagination() *Pagination

	// Sorts 返回排序设置
	Sorts() SortFields
}

// InsertOptions 数据插入Options
type InsertOptions interface {
	TransactionOptions
	Options() (interface{}, error)
	IDGenerator() IDGenerator
}

// UpdateOptions 数据更新Options
type UpdateOptions interface {
	TransactionOptions
	Options() (interface{}, error)
}

// DeleteOptions 数据删除Options
type DeleteOptions interface {
	TransactionOptions
	Options() (interface{}, error)
}
