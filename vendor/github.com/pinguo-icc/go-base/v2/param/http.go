package param

import (
	"context"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"

	"github.com/pinguo-icc/go-base/v2/iuser"
)

var RequestValueEnums = struct {
	Backend string
}{
	"backend",
}

var RequestKeyEnums = struct {
	Backend   string
	UserName  string
	UserEmail string
	Scope     string
}{
	"backend-key",
	"username-key",
	"useremail-key",
	"scopeKey",
}

const (
	HeaderScopeKey = "X-Pg-Scope"
)

// FromRequestHeader new CommonParam from http request header
func FromRequestHeader(h http.Header) *CommonParam {
	toInt64 := func(v string) int64 {
		i, _ := strconv.ParseInt(v, 10, 64)
		return i
	}
	toInt := func(v string) int {
		i, _ := strconv.Atoi(v)
		return i
	}

	lls := strings.SplitN(h.Get(PGLL), ",", 2)
	longitude, latitude := "", ""
	if len(lls) > 1 {
		longitude = lls[0]
		latitude = lls[1]
	}

	cp := &CommonParam{
		AppID:           h.Get(PGAppID),
		Platform:        h.Get(PGPlatform),
		ReqTime:         toInt64(h.Get(PGTime)),
		UserID:          h.Get(PGUserID),
		UserToken:       h.Get(PGUserToken),
		AppVersion:      h.Get(PGAppVersion),
		OSVersion:       h.Get(PGOSVersion),
		Model:           h.Get(PGModel),
		EID:             h.Get(PGEID),
		IDFA:            h.Get(PGFA),
		IDFV:            h.Get(PGFV),
		AID:             h.Get(PGAID),
		OAID:            h.Get(PGOAID),
		AAID:            h.Get(PGAAID),
		Longitude:       longitude,
		Latitude:        latitude,
		Channel:         h.Get(PGChannel),
		InitStamp:       toInt64(h.Get(PGInitStamp)),
		UpgradeStamp:    toInt64(h.Get(PGUpgradeStamp)),
		UtcOffset:       toInt(h.Get(PGUtcOffset)),
		Density:         toInt(h.Get(PGDensity)),
		ScreenSize:      h.Get(PGScreenSize),
		Language:        h.Get(PGLanguage),
		Locale:          h.Get(PGLocale),
		EncHeader:       toInt(h.Get(PGENCH)),
		EncBody:         toInt(h.Get(PGENCB)),
		Sign:            h.Get(PGSign),
		Debug:           toInt(h.Get(PGDebug)),
		MockGrayRatio:   nil,
		MockUserGroupID: h.Get(MockUserGroupID),
		MockVipStatus:   h.Get(MockVipStatus),
		MockOriginData:  h.Get(MockOriginData),
		DataEnv:         h.Get(PGDataEnv),
		PGEtag:          nil,
		MockCustomParam: h.Get(MockCustomParam),
		Region:          h.Get(PGRegion),
		StoreID:         h.Get(PGStoreID),
		EmployeeID:      h.Get(PGEmployeeID),
	}

	if _, ok := h[PGEtag]; ok {
		pgEtagStr := h.Get(PGEtag)
		cp.PGEtag = &pgEtagStr
	}

	if v, ok := h[MockGrayRatio]; ok && len(v) > 0 && v[0] != "" {
		if i, err := strconv.Atoi(v[0]); err != nil {
			cp.MockGrayRatio = &i
		}
	}

	return cp
}

type ctxKey struct{}

func Store(ctx context.Context, p *CommonParam) context.Context {
	return context.WithValue(ctx, ctxKey{}, p)
}

func FromContext(ctx context.Context) *CommonParam {
	v := ctx.Value(ctxKey{})
	if v != nil {
		return v.(*CommonParam)
	}
	return nil
}

// HTTPFilter create Params and store
func HTTPFilter() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			r = r.WithContext(Store(r.Context(), FromRequestHeader(r.Header)))
			next.ServeHTTP(rw, r)
		})
	}
}

// BackendParamsHTTPFilter grpc传输当前bff应用环境，表示是后台服务
func BackendParamsHTTPFilter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		userName := ""
		userEmail := ""

		if user, ok := iuser.FromContext(r.Context()); ok {
			// encode userName
			userName = base64.StdEncoding.EncodeToString([]byte(user.Name))
			userEmail = user.Email
		}

		_ = userName
		_ = userEmail
		metaData := map[string]string{
			RequestKeyEnums.Backend:   RequestValueEnums.Backend,
			RequestKeyEnums.Scope:     r.Header.Get(HeaderScopeKey),
			RequestKeyEnums.UserName:  userName,
			RequestKeyEnums.UserEmail: userEmail,
		}

		mCtx := AppendRequestToGrpcMetadata(r.Context(), metaData)
		next.ServeHTTP(rw, r.WithContext(mCtx))
	})
}
