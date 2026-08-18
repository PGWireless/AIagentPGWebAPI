package op

import (
	"go.mongodb.org/mongo-driver/bson"
)

var (
	// ~~~~~~~~~~~ Query Selectors ~~~~~~~~~~~~~~

	Eq  = wrap("$eq")
	Gt  = wrap("$gt")
	Gte = wrap("$gte")
	In  = wrap("$in")
	Lt  = wrap("$lt")
	Lte = wrap("$lte")
	Ne  = wrap("$ne")
	Nin = wrap("$nin")

	And = wrap("$and")
	Or  = wrap("$or")
	Not = wrap("$not")
	Nor = wrap("$nor")

	Exists = wrap("$exists")
	Type   = wrap("$type")

	Regex = wrap("$regex")
	Text  = wrap("$text")
	Where = wrap("$where")

	All       = wrap("$all")
	ElemMatch = wrap("$elemMatch")
	Size      = wrap("$size")

	// ~~~~~~~~~~~ Update Operators ~~~~~~~~~~~~~

	Inc         = wrap("$inc")
	Min         = wrap("$min")
	Max         = wrap("$max")
	Mul         = wrap("$mul")
	Rename      = wrap("$rename")
	Set         = wrap("$set")
	SetOnInsert = wrap("$setOnInsert")
	Unset       = wrap("$unset")
	AddToSet    = wrap("$addToSet")
	Pop         = wrap("$pop")
	Pull        = wrap("$pull")
	Push        = wrap("$push")
	PullAll     = wrap("$pullAll")
)

func wrap(operator string) func(value interface{}) bson.D {
	return func(value interface{}) bson.D {
		return bson.D{{Key: operator, Value: value}}
	}
}
