package dao

import (
	"context"
	"fmt"
)

var ErrorNotFound = fmt.Errorf("entity not found")

// Entity 实体|值对像等需要做数据存储的对象
type Entity interface {
	GetData() Data
	SetData(v Data)
}

// Data 数据
type Data interface {
	IsNew() bool
	GetID() interface{}
	SetID(v interface{})
	String() string
}

// DAO 常用查询接口
type DAO interface {
	Insert(ctx context.Context, entity Data, opts InsertOptions) (id interface{}, err error)
	Update(ctx context.Context, id interface{}, data Data, opts UpdateOptions) error
	Find(ctx context.Context, data interface{}, opts FindOptions) error
	Count(ctx context.Context, opts FindOptions) (int64, error)
	Delete(ctx context.Context, id interface{}, opts DeleteOptions) error
	FindOne(ctx context.Context, data Data, opts FindOptions) error
	FindByID(ctx context.Context, id interface{}, data Data, opts FindOptions) error
	BeginTransaction(ctx context.Context, tx TxOptions) (interface{}, error) // 目前没使用SQL, Mongodb中事务需求弱, 暂定
}

type IDGenerator interface {
	Next() interface{}
}
