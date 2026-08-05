package v1

import (
	"context"
	"testing"
	"time"

	kerr "github.com/go-kratos/kratos/v2/errors"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/iambridge"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	ucapi "github.com/pinguo-icc/usercenter-svc/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/server"
)

type fakeIAMMembershipClient struct {
	iamapi.MembershipAdministrationServiceClient
	response *iamapi.ListLoginTenantsResponse
	err      error
	request  *iamapi.ListLoginTenantsRequest
	metadata metadata.MD
}

func (f *fakeIAMMembershipClient) ListLoginTenants(
	ctx context.Context,
	req *iamapi.ListLoginTenantsRequest,
	_ ...grpc.CallOption,
) (*iamapi.ListLoginTenantsResponse, error) {
	f.request = req
	f.metadata, _ = metadata.FromOutgoingContext(ctx)
	return f.response, f.err
}

type fakeUserCenterClient struct {
	ucapi.UserCenterClient
	response *ucapi.UserWithToken
	err      error
	request  *ucapi.GetUserByMobileRequest
}

type fakeIAMAuthenticationClient struct {
	response *iambridge.AuthenticateResponse
	request  *iambridge.AuthenticateRequest
	metadata metadata.MD
}

func (f *fakeIAMAuthenticationClient) Authenticate(
	ctx context.Context,
	req *iambridge.AuthenticateRequest,
	_ ...grpc.CallOption,
) (*iambridge.AuthenticateResponse, error) {
	f.request = req
	f.metadata, _ = metadata.FromOutgoingContext(ctx)
	return f.response, nil
}

type fakeIAMSessionClient struct {
	iamapi.AuthenticationServiceClient
	response *iamapi.SelectTenantResponse
	request  *iamapi.SelectTenantRequest
	metadata metadata.MD
}

func (f *fakeIAMSessionClient) SelectTenant(
	ctx context.Context,
	req *iamapi.SelectTenantRequest,
	_ ...grpc.CallOption,
) (*iamapi.SelectTenantResponse, error) {
	f.request = req
	f.metadata, _ = metadata.FromOutgoingContext(ctx)
	return f.response, nil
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

func TestBuildLoginContextAggregatesIAMAuthorization(t *testing.T) {
	t.Parallel()

	now := time.Now()
	authClient := &fakeIAMAuthenticationClient{
		response: &iambridge.AuthenticateResponse{
			AccessToken:          "iam-access-token",
			AccessTokenExpiresAt: timestamppb.New(now.Add(15 * time.Minute)),
			Principal: &iambridge.PrincipalSnapshot{
				PrincipalId: "principal-1",
				Type:        iamapi.PrincipalTypeUser,
			},
		},
	}
	sessionClient := &fakeIAMSessionClient{
		response: &iamapi.SelectTenantResponse{
			Selection: &iamapi.TenantSelection{
				TenantId: "tenant-1",
				Source:   "session",
				ProofRef: "tenant-proof",
			},
			ExpiresAt: timestamppb.New(now.Add(5 * time.Minute)),
		},
	}
	scope := &iamapi.OrganizationScope{
		ScopeType: iamapi.ScopeTypeSelf,
		ScopeIds:  []string{"principal-1"},
	}
	tenantAccessClient := &fakeTenantAccessClient{
		resolved: &iamapi.ResolveTenantContextResponse{
			Context: &iamapi.TrustedAccessContext{OrganizationScope: scope},
		},
	}
	account := &Account{Handler: &server.Handler{
		IAMAuthenticationClient: authClient,
		IAMSessionClient:        sessionClient,
		IAMTenantAccessClient:   tenantAccessClient,
		IAMServiceID:            "smart-photo-studio-bff",
	}}
	user := &ucapi.UserWithToken{
		UserId:      "user-1",
		Mobile:      "13800138000",
		Token:       "usercenter-token",
		TokenExpire: 3600,
		TokenEnd:    now.Add(time.Hour).Unix(),
	}

	got, err := account.buildLoginContext(
		context.Background(),
		user,
		&iamapi.LoginTenant{Id: "tenant-1", Name: "租户一"},
		loginRequestMetadata{
			clientFingerprint: "device-1",
			requestID:         "request-1",
			traceID:           "trace-1",
		},
	)
	if err != nil {
		t.Fatalf("buildLoginContext() error = %v", err)
	}
	if got.Authorization.AccessToken == "" {
		t.Fatal("login authorization accessToken is empty")
	}
	credential, err := decodeAuthorizationCredential(got.Authorization.AccessToken)
	if err != nil {
		t.Fatalf("decodeAuthorizationCredential() error = %v", err)
	}
	if credential.IAMAccessToken != "iam-access-token" ||
		credential.ActorChain.GetEffectivePrincipalId() != "principal-1" ||
		credential.TenantSelection.GetTenantId() != "tenant-1" {
		t.Fatalf("authorization credential = %#v", credential)
	}
	if got.User.GetToken() != "" || got.User.GetTokenEnd() != 0 {
		t.Fatal("login context exposed the usercenter token")
	}
	if got.Permission.RequestedScope != scope {
		t.Fatalf("requestedScope = %#v", got.Permission.RequestedScope)
	}
	if authClient.request.GetUserCenterToken().GetToken() != "usercenter-token" {
		t.Fatal("IAM did not receive the usercenter token")
	}
	if sessionClient.request.GetSource() != "session" {
		t.Fatalf("tenant selection source = %q", sessionClient.request.GetSource())
	}
	if got := authClient.metadata.Get("authorization"); len(got) != 0 {
		t.Fatalf("Authenticate() authorization metadata = %v", got)
	}
	if got := sessionClient.metadata.Get("authorization"); len(got) != 1 || got[0] != "Bearer iam-access-token" {
		t.Fatalf("SelectTenant() authorization metadata = %v", got)
	}
	if got := tenantAccessClient.metadata.Get("x-pg-service-id"); len(got) != 1 || got[0] != "smart-photo-studio-bff" {
		t.Fatalf("ResolveTenantContext() service ID metadata = %v", got)
	}
	if got := tenantAccessClient.metadata.Get("authorization"); len(got) != 0 {
		t.Fatalf("ResolveTenantContext() unexpected authorization metadata = %v", got)
	}
	if got := tenantAccessClient.resolveRequest.GetRequestId(); got != "request-1" {
		t.Fatalf("ResolveTenantContext() request ID = %q", got)
	}
	if got := tenantAccessClient.resolveRequest.GetTraceId(); got != "trace-1" {
		t.Fatalf("ResolveTenantContext() trace ID = %q", got)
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
	if got := iamClient.metadata.Get("authorization"); len(got) != 0 {
		t.Fatalf("ListLoginTenants() authorization metadata = %v", got)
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

func TestListLoginTenantsDoesNotRequireIAMServiceID(t *testing.T) {
	t.Parallel()

	iamClient := &fakeIAMMembershipClient{response: &iamapi.ListLoginTenantsResponse{}}
	account := &Account{Handler: &server.Handler{
		IAMMembershipClient: iamClient,
	}}
	if _, err := account.listLoginTenants(context.Background(), "user-1"); err != nil {
		t.Fatalf("listLoginTenants() error = %v", err)
	}
	if got := iamClient.metadata.Get("authorization"); len(got) != 0 {
		t.Fatalf("ListLoginTenants() authorization metadata = %v", got)
	}
}
