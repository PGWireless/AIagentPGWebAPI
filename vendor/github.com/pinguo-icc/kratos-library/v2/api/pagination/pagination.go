package pagination

import (
	"google.golang.org/protobuf/encoding/protojson"
)

var pageMarshalOpt = protojson.MarshalOptions{
	EmitUnpopulated: false,
}

func (p *Pagination) MarshalJSON() ([]byte, error) {
	return pageMarshalOpt.Marshal(p)
}
