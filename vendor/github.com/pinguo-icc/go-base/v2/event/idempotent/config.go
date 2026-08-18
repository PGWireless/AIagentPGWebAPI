package idempotent

import (
	"time"
)

type Config struct {
	// 内存存储幂等关系
	Memory *MemoryConfig
	// redis 存储幂等关系
	Redis *RedisConfig
	// mongo存储幂等关系
	Mongo *MongoConfig
}

type RedisConfig struct {
	// redis 地址和配置
	Driver string
	TTL    time.Duration
}

type MongoConfig struct {
	// mongo 地址
	Dsn string
	// 存储关系的db名字
	DBName string
	// 存储关系的集合名字
	CollName string
	// 过期时间
	TTL time.Duration
}

type MemoryConfig struct {
	// NumCounters determines the number of counters (keys) to keep that hold
	// access frequency information. It's generally a good idea to have more
	// counters than the max cache capacity, as this will improve eviction
	// accuracy and subsequent hit ratios.
	//
	// For example, if you expect your cache to hold 1,000,000 items when full,
	// NumCounters should be 10,000,000 (10x). Each counter takes up roughly
	// 3 bytes (4 bits for each counter * 4 copies plus about a byte per
	// counter for the bloom filter). Note that the number of counters is
	// internally rounded up to the nearest power of 2, so the space usage
	// may be a little larger than 3 bytes * NumCounters.
	NumCounters int64
	// MaxCost can be considered as the cache capacity, in whatever units you
	// choose to use.
	//
	// For example, if you want the cache to have a max capacity of 100MB, you
	// would set MaxCost to 100,000,000 and pass an item's number of bytes as
	// the `cost` parameter for calls to Set. If new items are accepted, the
	// eviction process will take care of making room for the new item and not
	// overflowing the MaxCost value.
	MaxCost int64
	// BufferItems determines the size of Get buffers.
	//
	// Unless you have a rare use case, using `64` as the BufferItems value
	// results in good performance.
	BufferItems int64
	// Metrics determines whether cache statistics are kept during the cache's
	// lifetime. There *is* some overhead to keeping statistics, so you should
	// only set this flag to true when testing or throughput performance isn't a
	// major factor.
	Metrics bool

	// 过期时间
	TTL time.Duration
}
