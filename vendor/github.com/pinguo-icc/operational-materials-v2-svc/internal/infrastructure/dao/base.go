package dao

import (
	"time"
	"unicode"

	gdao "github.com/pinguo-icc/go-lib/v2/dao"
	"github.com/pinguo-icc/operational-basic-svc/pkg/denv"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const PosDatabaseName = "operational_materials"

type PosDatabaseSelector denv.DatabaseSelector

func NewPosDatabaseSelector(c *mongo.Client) PosDatabaseSelector {
	return denv.NewDatabaseSelector(
		c,
		PosDatabaseName,
		denv.WithCache(true),
	)
}

type (
	D        = bson.D
	E        = bson.E
	M        = bson.M
	A        = bson.A
	ObjectID = primitive.ObjectID
	ID       = primitive.ObjectID
)

func docID(v interface{}) D {
	return D{{Key: "_id", Value: v}}
}

func ele(key string, v interface{}) E {
	return E{Key: key, Value: v}
}

func regex(field string, value string) E {
	return E{Key: field, Value: primitive.Regex{Pattern: value, Options: "i"}}
}

type DatetimeDuration struct {
	Begin, End time.Time
}

func (d DatetimeDuration) cond(fieldName string) (E, bool) {
	cond := D{}
	if !d.Begin.IsZero() {
		cond = append(cond, ele("$gte", d.Begin))
	}
	if !d.End.IsZero() {
		cond = append(cond, ele("$lte", d.End))
	}

	if len(cond) == 0 {
		return E{}, false
	}

	return ele(fieldName, cond), true
}

func splitStringBySpace(s string) []string {
	r := make([]string, 0)
	begin := 0
	for i, v := range s {
		if unicode.IsSpace(v) {
			if i > begin {
				r = append(r, s[begin:i])
			}
			begin = i + 1
		}
	}

	if begin < len(s) {
		r = append(r, s[begin:])
	}

	return r
}

type EditInfo struct {
	CreatedAt time.Time
	UpdatedAt time.Time
	Creator   string
	Editor    string
}

func NewDatabaseSelector(c *mongo.Client, cfg *gdao.MongodbConfig) denv.DatabaseSelector {
	return denv.NewDatabaseSelector(
		c,
		cfg.Database,
		denv.WithCache(true),
	)
}

func NewDatabase(c *mongo.Client, cfg *gdao.MongodbConfig) (*mongo.Database, error) {
	return c.Database(cfg.Database), nil
}

var jsVersionParseFunc = `function(value){
	if (value == "" || value === undefined) {
		return 0
    }
	// throw new Error(typeof v);

	var v = value.toString();

	let preVal = 99;

	v = v.replace(/^v/, '')
	
	const parts = v.split('.', 3);

	var parsePreRelease = function(v) {
		v = v.toLowerCase();
		let preIdx = -1;
		let r;
		let ri;
	  
		for (let i = 0; i < preRelease.length; i++) {
		  if (v.startsWith(preRelease[i])) {
			preIdx = i;
			r = v.replace(preRelease[i], '');
			r = r.replace(/^\./, '');
			break;
		  }
		}
	  
		if (preIdx === -1) {
		  throw new Error('invalid param preIdx == -1');
		}
	  
		if (r !== '') {
		  try {
			ri = parseInt(r);
		  } catch (e) {
			throw new Error('invalid param ri strconv failed');
		  }
		  
		  if (isNaN(ri) || ri < 0 || ri > 9) {
			throw new Error('invalid param ri < 0 || ri > 9');
		  }
		}
	  
		return (preIdx + 1) * 10 + ri;
	  }

	if (parts.length !== 3) {
		return 0
	}
	
	for (let i = 0; i < 3; i++) {
	  if (parts[i].startsWith('-')) {
		throw new Error('invalid param parts[i].startsWith-');
	  }
	}
	
	let major, minor, patch;
	try {
	  major = parseInt(parts[0]);
	  minor = parseInt(parts[1]);
	} catch (e) {
	  throw new Error('invalid param');
	}
	
	if (isNaN(major) || isNaN(minor)) {
	  throw new Error('invalid param');
	}
	
	try {
	  if (parts[2].includes('-')) {
		const s = parts[2].split('-', 2);
		
		if (s.length !== 2) {
		  throw new Error('invalid param');
		}
		
		parts[2] = s[0];
		preVal = parsePreRelease(s[1]);
	  }
	  
	  patch = parseInt(parts[2]);
	} catch (e) {
	  throw new Error('invalid param');
	}
	
	if (isNaN(patch)) {
	  throw new Error('invalid param');
	}
	
	if (major === 0 && minor === 0 && patch === 0) {
	  throw new Error('invalid param');
	}
	
	if (minor > 999 || patch > 999) {
	  throw new Error('invalid param, too big');
	}
	
	const m = 1e8;
	const mi = 1e5;
	const p = 100;
	
	const ver = major * m + minor * mi + patch * p + preVal;
	// throw new Error(ver);
	// throw new Error(typeof ver);

	return ver;
  }`
