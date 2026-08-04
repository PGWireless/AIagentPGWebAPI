package v1

import (
	"strconv"
	"strings"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	fieldvalue "github.com/pinguo-icc/field-definitions/pkg/fieldvalue2"
	"github.com/pinguo-icc/go-base/v2/ierr"
	"github.com/pinguo-icc/go-base/v2/iplocator"
	pver "github.com/pinguo-icc/go-base/v2/version"
	opmapi "github.com/pinguo-icc/operational-materials-v2-svc/api"
	"google.golang.org/protobuf/proto"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/cparam"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

type MaterialPositions struct {
	*server.Handler
	IPLocator *iplocator.Locator
}

// RoutesV2 素材位v2接口
func (o *MaterialPositions) RoutesV2(r *khttp.Router) {
	r.GET("/material-positions/{position}/categories", server.HandlerFunc(o.Categories), iplocator.FilterWithCountry(o.IPLocator))
	r.GET("/material-positions/{position}/materials", server.HandlerFunc(o.Materials), iplocator.FilterWithCountry(o.IPLocator))
	r.GET("/material-positions/material/detail", server.HandlerFunc(o.MaterialDetail))
}

func (o *MaterialPositions) RoutesV4(r *khttp.Router) {
	r.GET("/material-positions/{position}/materials", server.HandlerFunc(o.MaterialsV4), iplocator.FilterWithCountry(o.IPLocator))
	r.GET("/material-positions/materials/detail", server.HandlerFunc(o.MaterialDetailV4))
	r.GET("/material-positions/{position}/categories", server.HandlerFunc(o.CategoriesV4), iplocator.FilterWithCountry(o.IPLocator))
	r.GET("/material-positions/categories/detail", server.HandlerFunc(o.CategoriesDetail))
}

type CategoryResponse struct {
	Items []*fieldvalue.PlaceResponse_Plan `json:"items"`
}

type DetailsResponse struct {
	Items []*fieldvalue.MFieldValue `json:"items"`
}

// Categories /v2/material-positions/{position}/categories?vipStatus=
func (m *MaterialPositions) Categories(ctx Context) (interface{}, error) {
	return m.categories(ctx, ctx.Vars().Get("position"), nil)
}

type MaterialRequest struct {
	VIPStatus string `json:"vipStatus"`
	Cates     string `json:"cates"`
	PageType  string `json:"pageType"`
	ScrollID  string `json:"scrollID"`
	PageSize  int    `json:"pageSize"`
}
type MaterialResponse struct {
	ScrollID string                           `json:"scrollID"`
	Items    []*fieldvalue.PlaceResponse_Plan `json:"items"`
}

type MaterialResponseV4 struct {
	Items []*fieldvalue.PlaceResponse_Plan `json:"items"`
}

// /v2/material-positions/{position}/materials?vipStatus=&cates
func (m *MaterialPositions) Materials(ctx Context) (interface{}, error) {
	return m.materials(ctx, ctx.Vars().Get("position"), nil)
}

func (m *MaterialPositions) rewriteForUserData(ctx Context, in *opmapi.UserData, cp *cparam.Params) {
	header := ctx.Header()

	forNewUser := "0"
	if v := server.IsNewUser(cp, ctx.Request()); v {
		forNewUser = "1"
	}
	in.Properties["fornewuser"] = forNewUser

	if v := header.Get("Pg-Mock-Grayratio"); v != "" {
		if d, err := strconv.Atoi(v); err == nil && d > 0 {
			in.ForceGrayGroup = uint32(d)
		}
	}

	if v := header.Get("Pg-Mock-Vipstatus"); v != "" {
		in.Properties["vipstatus"] = v
	}

	if v := header.Get("Pg-Mock-Country"); v != "" {
		in.Properties["country"] = v
	}
	// TODO  Pg-Mock-Usergroupid 精准用户群
}

var materialPosEmptyResp = []struct{}{}

func (m *MaterialPositions) MaterialDetail(ctx Context) (any, error) {
	type MaterialDetailRequest struct {
		Ids      string `json:"ids"`
		WithRefs bool   `json:"withRefs"`
		Filter   bool   `json:"filter"`
	}

	req := new(MaterialDetailRequest)
	err := ctx.BindQuery(req)
	if err != nil {
		return nil, err
	}
	if req.Ids == "" {
		return nil, ierr.InvalidArgument("ids is empty", "ids 不能为空")
	}

	cp := cparam.FromContext(ctx)
	if cp == nil {
		return nil, ierr.InvalidArgument("parse common params failed", "解析公共请求参数发生错误")
	}

	clientVer, err := pver.Parse(cp.AppVersion)
	if err != nil {
		return nil, ierr.InvalidArgument(err.Error(), "请求参数版本号有误")
	}

	materialIDs := strings.Split(req.Ids, ",")
	mdres, err := m.Handler.MaterialPositionsClient.MaterialDetail(ctx, &opmapi.MaterialDetailRequest{
		Scope:         cp.AppID,
		Platform:      cp.Platform,
		ClientVersion: int64(clientVer),
		WithRefes:     req.WithRefs,
		Ids:           materialIDs,
		Language:      cp.Language,
		Filter:        req.Filter,
	})
	if err != nil {
		return nil, err
	}
	if len(mdres.Materials) == 0 {
		return materialPosEmptyResp, nil
	}
	return mdres.Materials, nil
}

func (m *MaterialPositions) categories(ctx Context, posCode string, reqBuilder func(*opmapi.PlaceCategoriesRequest)) (interface{}, error) {

	cp := cparam.FromContext(ctx)
	if cp == nil {
		return nil, ierr.InvalidArgument("parse common params failed", "解析公共请求参数发生错误")
	}

	clientVer, err := pver.Parse(cp.AppVersion)
	if err != nil {
		return nil, ierr.InvalidArgument(err.Error(), "请求参数版本号有误")
	}

	in := &opmapi.PlaceCategoriesRequest{
		Scope:         cp.AppID,
		PosCode:       posCode,
		Platform:      cp.Platform,
		ClientVersion: int64(clientVer),
		UserData: &opmapi.UserData{
			UserId:   cp.UserID,
			DeviceId: cp.EID,
			Properties: map[string]string{
				"language":  cp.Language,
				"locale":    cp.Locale,
				"vipstatus": ctx.Form().Get("vipStatus"),
				"country":   iplocator.CountryCodeFromCtx(ctx),
				"platform":  cp.Platform,
			},
			UtcOffset: int32(cp.UtcOffset),
			Language:  cp.Language,
		},
		Prefetch: cparam.GetPrefetch(cp),
	}
	// 添加自定义属性
	for k, v := range customProperties(ctx) {
		in.UserData.Properties[k] = v
	}

	m.rewriteForUserData(ctx, in.UserData, cp)

	if reqBuilder != nil {
		reqBuilder(in)
	}

	placeResp, err := m.Handler.MaterialPositionsClient.PlaceCategories(ctx, in)
	if err != nil {
		return nil, err
	}

	if len(placeResp.List) == 0 {
		return &CategoryResponse{Items: []*fieldvalue.PlaceResponse_Plan{}}, nil
	}

	return &CategoryResponse{Items: placeResp.List}, nil
}

func (m *MaterialPositions) generateCategoriesRequestParams(ctx Context) (*opmapi.PlaceCategoriesRequest, error) {
	posCode := ctx.Vars().Get("position")
	cp := cparam.FromContext(ctx)
	if cp == nil {
		return nil, ierr.InvalidArgument("parse common params failed", "解析公共请求参数发生错误")
	}

	clientVer, err := pver.Parse(cp.AppVersion)
	if err != nil {
		return nil, ierr.InvalidArgument(err.Error(), "请求参数版本号有误")
	}
	returnCurrPlan, _ := strconv.ParseBool(ctx.Form().Get("returnCurrPlan"))
	in := &opmapi.PlaceCategoriesRequest{
		Scope:         cp.AppID,
		PosCode:       posCode,
		Platform:      cp.Platform,
		ClientVersion: int64(clientVer),
		UserData: &opmapi.UserData{
			UserId:   cp.UserID,
			DeviceId: cp.EID,
			Properties: map[string]string{
				"language":  cp.Language,
				"locale":    cp.Locale,
				"vipstatus": ctx.Form().Get("vipStatus"),
				"country":   iplocator.CountryCodeFromCtx(ctx),
				"platform":  cp.Platform,
			},
			UtcOffset: int32(cp.UtcOffset),
			Language:  cp.Language,
		},
		Prefetch:       cparam.GetPrefetch(cp),
		ReturnCurrPlan: returnCurrPlan,
	}
	// 添加自定义属性
	for k, v := range customProperties(ctx) {
		in.UserData.Properties[k] = v
	}

	m.rewriteForUserData(ctx, in.UserData, cp)

	return in, nil
}

func (m *MaterialPositions) CategoriesV4(ctx Context) (interface{}, error) {
	in, err := m.generateCategoriesRequestParams(ctx)
	if err != nil {
		return nil, err
	}

	placeResp, err := m.Handler.MaterialPositionsClient.PlaceCategoriesV4(ctx, in)
	if err != nil {
		return nil, err
	}

	if len(placeResp.List) == 0 {
		return &CategoryResponse{Items: []*fieldvalue.PlaceResponse_Plan{}}, nil
	}

	return &CategoryResponse{Items: placeResp.List}, nil
}

func (m *MaterialPositions) CategoriesDetail(ctx Context) (any, error) {
	ids := ctx.Query().Get("ids")
	if ids == "" {
		return nil, ierr.InvalidArgument("ids is empty", "ids 不能为空")
	}
	cp := cparam.FromContext(ctx)
	if cp == nil {
		return nil, ierr.InvalidArgument("parse common params failed", "解析公共请求参数发生错误")
	}

	clientVer, err := pver.Parse(cp.AppVersion)
	if err != nil {
		return nil, ierr.InvalidArgument(err.Error(), "请求参数版本号有误")
	}

	cateIDs := strings.Split(ids, ",")
	res, err := m.Handler.MaterialPositionsClient.PlaceCategoryDetail(ctx, &opmapi.CategoryDetailRequest{
		Scope:         cp.AppID,
		Platform:      cp.Platform,
		ClientVersion: int64(clientVer),
		Ids:           cateIDs,
		Language:      cp.Language,
		NoFilter:      false,
	})

	if err != nil {
		return nil, err
	}

	return &DetailsResponse{Items: res.Items}, nil
}

func (m *MaterialPositions) MaterialCategory(ctx Context) (interface{}, error) {
	type Response struct {
		ScrollID   string                           `json:"scrollID"`
		Materials  []*fieldvalue.PlaceResponse_Plan `json:"materials"`
		Categories []*fieldvalue.PlaceResponse_Plan `json:"categories"`
	}
	req := new(MaterialRequest)
	if err := ctx.BindQuery(req); err != nil {
		return nil, err
	}
	posCode := strings.TrimSpace(ctx.Query().Get("codes"))
	if posCode == "" {
		return nil, ierr.InvalidArgument("codes is empty")
	}
	cates := &CategoryResponse{Items: []*fieldvalue.PlaceResponse_Plan{}}
	if (req.PageType == "" || req.PageType == "all") ||
		(req.PageType != "" && req.PageType != "all" && req.ScrollID == "") {
		// 当前不需要分页 || (当前需要分页&&当前是第一页)
		icates, err := m.categories(ctx, posCode, nil)
		if err != nil {
			return nil, err
		}
		cates = icates.(*CategoryResponse)

	}
	imaterials, err := m.materials(ctx, posCode, nil)
	if err != nil {
		return nil, err
	}
	materials := imaterials.(*MaterialResponse)

	return &Response{ScrollID: materials.ScrollID, Categories: cates.Items, Materials: materials.Items}, nil
}

func (m *MaterialPositions) materials(ctx Context, posCode string, reqBuilder func(*opmapi.PlaceMaterialsRequest)) (interface{}, error) {

	cp := cparam.FromContext(ctx)
	if cp == nil {
		return nil, ierr.InvalidArgument("parse common params failed", "解析公共请求参数发生错误")
	}

	clientVer, err := pver.Parse(cp.AppVersion)
	if err != nil {
		return nil, ierr.InvalidArgument(err.Error(), "请求参数版本号有误")
	}
	req := new(MaterialRequest)
	if err := ctx.BindQuery(req); err != nil {
		return nil, err
	}

	var cates []string
	if _cates := req.Cates; _cates != "" {
		cates = strings.Split(_cates, ",")
	}

	in := &opmapi.PlaceMaterialsRequest{
		Scope:         cp.AppID,
		PosCode:       posCode,
		Platform:      cp.Platform,
		ClientVersion: int64(clientVer),
		UserData: &opmapi.UserData{
			UserId:   cp.UserID,
			DeviceId: cp.EID,
			Properties: map[string]string{
				"language":  cp.Language,
				"locale":    cp.Locale,
				"vipstatus": req.VIPStatus,
				"country":   iplocator.CountryCodeFromCtx(ctx),
				"platform":  cp.Platform,
			},
			Language:  cp.Language,
			UtcOffset: int32(cp.UtcOffset),
		},
		Prefetch: cparam.GetPrefetch(cp),
		Cates:    cates,
		PageType: req.PageType,
		ScrollID: req.ScrollID,
		PageSize: int64(req.PageSize),
	}
	// 添加自定义属性
	for k, v := range customProperties(ctx) {
		in.UserData.Properties[k] = v
	}

	m.rewriteForUserData(ctx, in.UserData, cp)

	if reqBuilder != nil {
		reqBuilder(in)
	}

	placeResp, err := m.Handler.MaterialPositionsClient.PlaceMaterialsV2(ctx, in)
	if err != nil {
		return nil, err
	}

	if len(placeResp.List) == 0 {
		return &MaterialResponse{ScrollID: "", Items: []*fieldvalue.PlaceResponse_Plan{}}, nil
	}

	return &MaterialResponse{ScrollID: placeResp.ScrollID, Items: placeResp.List}, nil
}

func (m *MaterialPositions) genReq(ctx Context, posCode string, reqBuilder func(*opmapi.PlaceMaterialsRequest)) (*opmapi.PlaceMaterialsRequest, error) {
	cp := cparam.FromContext(ctx)
	if cp == nil {
		return nil, ierr.InvalidArgument("parse common params failed", "解析公共请求参数发生错误")
	}

	clientVer, err := pver.Parse(cp.AppVersion)
	if err != nil {
		return nil, ierr.InvalidArgument(err.Error(), "请求参数版本号有误")
	}
	req := new(MaterialRequest)
	if err := ctx.BindQuery(req); err != nil {
		return nil, err
	}

	var cates []string
	if _cates := req.Cates; _cates != "" {
		cates = strings.Split(_cates, ",")
	}
	returnCurrPlan, _ := strconv.ParseBool(ctx.Form().Get("returnCurrPlan"))
	in := &opmapi.PlaceMaterialsRequest{
		Scope:         cp.AppID,
		PosCode:       posCode,
		Platform:      cp.Platform,
		ClientVersion: int64(clientVer),
		UserData: &opmapi.UserData{
			UserId:   cp.UserID,
			DeviceId: cp.EID,
			Properties: map[string]string{
				"language":  cp.Language,
				"locale":    cp.Locale,
				"vipstatus": req.VIPStatus,
				"country":   iplocator.CountryCodeFromCtx(ctx),
				"platform":  cp.Platform,
			},
			Language:  cp.Language,
			UtcOffset: int32(cp.UtcOffset),
		},
		Prefetch:       cparam.GetPrefetch(cp),
		Cates:          cates,
		PageType:       req.PageType,
		ScrollID:       req.ScrollID,
		PageSize:       int64(req.PageSize),
		ReturnCurrPlan: returnCurrPlan,
	}
	// 添加自定义属性
	for k, v := range customProperties(ctx) {
		in.UserData.Properties[k] = v
	}

	m.rewriteForUserData(ctx, in.UserData, cp)

	if reqBuilder != nil {
		reqBuilder(in)
	}

	return in, nil
}

func (m *MaterialPositions) MaterialsV4(ctx Context) (interface{}, error) {
	in, err := m.genReq(ctx, ctx.Vars().Get("position"), nil)
	if err != nil {
		return nil, err
	}

	placeRespData, err := m.Handler.MaterialPositionsClient.PlaceMaterialsV4(ctx, in)
	if err != nil {
		return nil, err
	}

	placeResp := &fieldvalue.PlaceResponse{}

	if err := proto.Unmarshal(placeRespData.Data, placeResp); err != nil {
		return nil, ierr.InternalServer(err.Error(), err.Error())
	}

	if len(placeResp.List) == 0 {
		return &MaterialResponseV4{Items: []*fieldvalue.PlaceResponse_Plan{}}, nil
	}

	return &MaterialResponseV4{Items: placeResp.List}, nil
}

func (m *MaterialPositions) MaterialDetailV4(ctx Context) (any, error) {
	type MaterialDetailRequest struct {
		Ids      string `json:"ids"`
		WithRefs bool   `json:"withRefs"`
		NoFilter bool   `json:"noFilter"`
	}

	req := new(MaterialDetailRequest)
	err := ctx.BindQuery(req)
	if err != nil {
		return nil, err
	}
	if req.Ids == "" {
		return nil, ierr.InvalidArgument("ids is empty", "ids 不能为空")
	}

	cp := cparam.FromContext(ctx)
	if cp == nil {
		return nil, ierr.InvalidArgument("parse common params failed", "解析公共请求参数发生错误")
	}

	clientVer, err := pver.Parse(cp.AppVersion)
	if err != nil {
		return nil, ierr.InvalidArgument(err.Error(), "请求参数版本号有误")
	}

	materialIDs := strings.Split(req.Ids, ",")
	mdres, err := m.Handler.MaterialPositionsClient.MaterialDetailV4(ctx, &opmapi.MaterialDetailRequestV4{
		Scope:         cp.AppID,
		Platform:      cp.Platform,
		ClientVersion: int64(clientVer),
		Ids:           materialIDs,
		Language:      cp.Language,
		NoFilter:      req.NoFilter,
		Channel:       cp.Channel,
		UtcOffset:     int32(cp.UtcOffset),
		Prefetch:      cparam.GetPrefetch(cp),
	})
	if err != nil {
		return nil, err
	}
	if len(mdres.Items) == 0 {
		return &DetailsResponse{}, nil
	}

	return &DetailsResponse{
		Items: mdres.GetItems(),
	}, nil
}
