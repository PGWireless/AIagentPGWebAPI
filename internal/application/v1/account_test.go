package v1

import (
	"context"
	"testing"

	kerr "github.com/go-kratos/kratos/v2/errors"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	ucapi "github.com/pinguo-icc/usercenter-svc/api"
	"google.golang.org/grpc"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

type fakeIAMMembershipClient struct {
	iamapi.MembershipAdministrationServiceClient
	response *iamapi.ListLoginTenantsResponse
	err      error
	request  *iamapi.ListLoginTenantsRequest
}

func (f *fakeIAMMembershipClient) ListLoginTenants(
	_ context.Context,
	req *iamapi.ListLoginTenantsRequest,
	_ ...grpc.CallOption,
) (*iamapi.ListLoginTenantsResponse, error) {
	f.request = req
	return f.response, f.err
}

type fakeUserCenterClient struct {
	ucapi.UserCenterClient
	response *ucapi.UserWithToken
	err      error
	request  *ucapi.GetUserByMobileRequest
}

func (f *fakeUserCenterClient) GetUserByMobile(
	_ context.Context,
	req *ucapi.GetUserByMobileRequest,
	_ ...grpc.CallOption,
) (*ucapi.UserWithToken, error) {
	f.request = req
	return f.response, f.err
}

func TestSendMobileVerifyCodeRequestToUserCenterRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		request   SendMobileVerifyCodeRequest
		wantCC    int32
		wantScene string
		wantVoice int32
		wantErr   bool
	}{
		{
			name:      "defaults",
			request:   SendMobileVerifyCodeRequest{Mobile: "13800138000"},
			wantCC:    defaultCountryCode,
			wantScene: loginScene,
		},
		{
			name: "explicit values",
			request: SendMobileVerifyCodeRequest{
				Mobile: "13800138000", CC: "1", Type: "login_resend", IsVoice: "1",
			},
			wantCC:    1,
			wantScene: "login_resend",
			wantVoice: 1,
		},
		{
			name:      "zero voice is valid",
			request:   SendMobileVerifyCodeRequest{Mobile: "13800138000", IsVoice: "0"},
			wantCC:    defaultCountryCode,
			wantScene: loginScene,
		},
		{
			name:    "mobile is required",
			request: SendMobileVerifyCodeRequest{},
			wantErr: true,
		},
		{
			name: "reject unrelated scene",
			request: SendMobileVerifyCodeRequest{
				Mobile: "13800138000", Type: "destroy",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := tt.request.toUserCenterRequest()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("toUserCenterRequest() error = %v", err)
			}
			if got.Cc != tt.wantCC || got.Scene != tt.wantScene || got.IsVoice != tt.wantVoice {
				t.Fatalf(
					"toUserCenterRequest() = cc:%d scene:%q isVoice:%d",
					got.Cc,
					got.Scene,
					got.IsVoice,
				)
			}
		})
	}
}

func TestLoginTenant(t *testing.T) {
	t.Parallel()

	account := &Account{
		Handler: &server.Handler{
			IAMMembershipClient: &fakeIAMMembershipClient{
				response: &iamapi.ListLoginTenantsResponse{
					Tenants: []*iamapi.LoginTenant{
						{Id: "tenant-1", Name: "租户一"},
						{Id: "tenant-2", Name: "租户二"},
					},
				},
			},
		},
	}

	tenant, err := account.loginTenant(context.Background(), "user-1", "tenant-2")
	if err != nil {
		t.Fatalf("loginTenant() error = %v", err)
	}
	if tenant.GetId() != "tenant-2" {
		t.Fatalf("loginTenant() tenant ID = %q", tenant.GetId())
	}

	_, err = account.loginTenant(context.Background(), "user-1", "tenant-3")
	if !kerr.IsForbidden(err) {
		t.Fatalf("loginTenant() error = %v, want forbidden", err)
	}
}

func TestListLoginTenantsByMobile(t *testing.T) {
	t.Parallel()

	userCenterClient := &fakeUserCenterClient{
		response: &ucapi.UserWithToken{UserId: "user-1"},
	}
	iamClient := &fakeIAMMembershipClient{
		response: &iamapi.ListLoginTenantsResponse{
			Tenants: []*iamapi.LoginTenant{{Id: "tenant-1", Name: "租户一"}},
		},
	}
	account := &Account{
		Handler: &server.Handler{
			UserCenterClient:    userCenterClient,
			IAMMembershipClient: iamClient,
		},
	}

	got, err := account.listLoginTenantsByMobile(context.Background(), " 13800138000 ")
	if err != nil {
		t.Fatalf("listLoginTenantsByMobile() error = %v", err)
	}
	if len(got.GetTenants()) != 1 || got.GetTenants()[0].GetId() != "tenant-1" {
		t.Fatalf("listLoginTenantsByMobile() tenants = %v", got.GetTenants())
	}
	if userCenterClient.request.GetMobile() != "13800138000" {
		t.Fatalf("GetUserByMobile() mobile = %q", userCenterClient.request.GetMobile())
	}
	if userCenterClient.request.GetCc() != defaultCountryCode {
		t.Fatalf("GetUserByMobile() cc = %d", userCenterClient.request.GetCc())
	}
	if userCenterClient.request.GetWithToken() {
		t.Fatal("GetUserByMobile() unexpectedly requested a token")
	}
	if iamClient.request.GetUserId() != "user-1" {
		t.Fatalf("ListLoginTenants() userID = %q", iamClient.request.GetUserId())
	}
}

func TestListLoginTenantsByMobileRequiresMobile(t *testing.T) {
	t.Parallel()

	account := &Account{Handler: &server.Handler{}}
	_, err := account.listLoginTenantsByMobile(context.Background(), " ")
	if !kerr.IsBadRequest(err) {
		t.Fatalf("listLoginTenantsByMobile() error = %v, want bad request", err)
	}
}
