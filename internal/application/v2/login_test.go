package v2

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
	serverpkg "github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
	ucapi "github.com/pinguo-icc/usercenter-svc/api"
	"google.golang.org/grpc"
)

type fakeLoginUserCenterClient struct {
	ucapi.UserCenterClient
	response *ucapi.UserWithToken
	err      error
	request  *ucapi.GetUserByMobileRequest
}

func (f *fakeLoginUserCenterClient) GetUserByMobile(
	_ context.Context,
	request *ucapi.GetUserByMobileRequest,
	_ ...grpc.CallOption,
) (*ucapi.UserWithToken, error) {
	f.request = request
	return f.response, f.err
}

type fakeLoginContextBuilder struct {
	response any
	err      error
	user     *ucapi.UserWithToken
	tenantID string
}

func (f *fakeLoginContextBuilder) BuildLoginResponse(
	_ Context,
	user *ucapi.UserWithToken,
	tenantID string,
) (any, error) {
	f.user = user
	f.tenantID = tenantID
	return f.response, f.err
}

func newLoginTestServer(
	userCenterClient ucapi.UserCenterClient,
	builder LoginContextBuilder,
) *khttp.Server {
	server := khttp.NewServer()
	login := &Login{
		Handler: &serverpkg.Handler{
			UserCenterClient: userCenterClient,
		},
		LoginContextBuilder: builder,
		MobileResolver:      testEmailMobileResolver(),
	}
	login.Routes(server.Route("/v2/login"))
	return server
}

func TestVerifySessionBuildsLoginFromConfiguredEmailMobile(t *testing.T) {
	user := &ucapi.UserWithToken{UserId: "user-1", Token: "usercenter-token"}
	userCenterClient := &fakeLoginUserCenterClient{response: user}
	builder := &fakeLoginContextBuilder{
		response: map[string]any{"loginContext": map[string]any{"status": "ok"}},
	}
	server := newLoginTestServer(userCenterClient, builder)

	request := httptest.NewRequest(
		http.MethodPost,
		"/v2/login/verify-session",
		strings.NewReader(`{"tenantID":" tenant-1 "}`),
	)
	request.Header.Set("Content-Type", "application/json")
	addValidOACookie(request)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if userCenterClient.request == nil {
		t.Fatal("GetUserByMobile was not called")
	}
	if userCenterClient.request.GetMobile() != "18008008005" ||
		userCenterClient.request.GetCc() != temporaryLoginCountryCode ||
		!userCenterClient.request.GetWithToken() {
		t.Fatalf("GetUserByMobile request = %#v", userCenterClient.request)
	}
	if builder.user != user || builder.tenantID != "tenant-1" {
		t.Fatalf("builder input user = %#v, tenantID = %q", builder.user, builder.tenantID)
	}
}

func TestVerifySessionRejectsEmailWithoutMobileMapping(t *testing.T) {
	userCenterClient := &fakeLoginUserCenterClient{
		response: &ucapi.UserWithToken{UserId: "user-1", Token: "usercenter-token"},
	}
	server := newLoginTestServer(userCenterClient, &fakeLoginContextBuilder{})

	request := httptest.NewRequest(
		http.MethodPost,
		"/v2/login/verify-session",
		strings.NewReader(`{"tenantID":"tenant-1"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	addValidOACookieForEmail(request, "unknown@example.com")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if userCenterClient.request != nil {
		t.Fatal("GetUserByMobile was called without an email-mobile mapping")
	}
}

func TestVerifySessionRequiresOACookieBeforeUserCenter(t *testing.T) {
	userCenterClient := &fakeLoginUserCenterClient{
		response: &ucapi.UserWithToken{UserId: "user-1", Token: "usercenter-token"},
	}
	server := newLoginTestServer(userCenterClient, &fakeLoginContextBuilder{})

	request := httptest.NewRequest(
		http.MethodPost,
		"/v2/login/verify-session",
		strings.NewReader(`{"tenantID":"tenant-1"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if userCenterClient.request != nil {
		t.Fatal("GetUserByMobile was called before OA Cookie authentication")
	}
}

func TestVerifySessionRequiresTenantID(t *testing.T) {
	userCenterClient := &fakeLoginUserCenterClient{
		response: &ucapi.UserWithToken{UserId: "user-1", Token: "usercenter-token"},
	}
	server := newLoginTestServer(userCenterClient, &fakeLoginContextBuilder{})

	request := httptest.NewRequest(
		http.MethodPost,
		"/v2/login/verify-session",
		strings.NewReader(`{}`),
	)
	request.Header.Set("Content-Type", "application/json")
	addValidOACookie(request)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if userCenterClient.request != nil {
		t.Fatal("GetUserByMobile was called without tenantID")
	}
}

func TestVerifySessionRejectsEmptyUserCenterToken(t *testing.T) {
	userCenterClient := &fakeLoginUserCenterClient{
		response: &ucapi.UserWithToken{UserId: "user-1"},
	}
	builder := &fakeLoginContextBuilder{err: errors.New("must not run")}
	server := newLoginTestServer(userCenterClient, builder)

	request := httptest.NewRequest(
		http.MethodPost,
		"/v2/login/verify-session",
		strings.NewReader(`{"tenantID":"tenant-1"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	addValidOACookie(request)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if builder.user != nil {
		t.Fatal("login context builder was called with an empty UserCenter token")
	}
}
