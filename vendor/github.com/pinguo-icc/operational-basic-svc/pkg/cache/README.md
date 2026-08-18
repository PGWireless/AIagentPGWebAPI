# Dynamic Cache

以数据ID为作为缓存数据的Key，在“数据环境”中不适用。一个数据库文档的ID，在不同数据环境中可以相同，因此缓存Key需要做相应的适配。
同时本包提供监听 MongoDB Change Streams 删除缓存的功能，以方便业务接入。

本包在运行时具有两类不同的上下文环境：

* gRPC
* Background processes
