package dao

import "math"

const (
	SortFieldAsc  = "asc"
	SortFieldDesc = "desc"
)

type SortFields []*SortField

func NewPagination() *Pagination {
	p := &Pagination{}
	p.SetPage(1).SetPageSize(20)
	return p
}

func (x *Pagination) ResetPage() *Pagination {
	x.SetTotal(0)
	x.SetPage(1)
	x.SetPageSize(x.GetPageSize())
	return x
}

func (x *Pagination) SetTotal(v int32) *Pagination {
	x.Total = v
	x.CalcTotalPage()
	return x
}

func (x *Pagination) SetSorts(v SortFields) *Pagination {
	x.SortFields = v
	return x
}

func (x *Pagination) SetPageSize(v int32) *Pagination {
	if v <= 0 {
		v = 20
	}
	x.PageSize = v
	x.CalcTotalPage()
	return x
}

func (x *Pagination) SetPage(v int32) *Pagination {
	if v <= 0 {
		v = 1
	}
	x.Page = v
	x.CalcTotalPage()
	return x
}

func (x *Pagination) CalcTotalPage() int32 {
	if x.Total == 0 {
		x.TotalPage = 0
		return x.TotalPage
	}
	x.TotalPage = int32(math.Ceil(float64(x.GetTotal()) / float64(x.GetPageSize())))
	return x.TotalPage
}

func (x *Pagination) Offset() int32 {
	return x.GetPageSize() * (x.GetPage() - 1)
}
