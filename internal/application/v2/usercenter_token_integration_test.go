package v2

import (
	"context"
	"os"
	"testing"
	"time"

	baseparam "github.com/pinguo-icc/go-base/v2/param"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/cparam"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/iambridge"
	iamapi "github.com/pinguo-icc/smart-photo-studio-iam-svc/api/v1/iam"
	ucapi "github.com/pinguo-icc/usercenter-svc/api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

const (
	userCenterTokenProbeEnabledEnv = "RUN_USERCENTER_TOKEN_PROBE"
	userCenterTokenProbeAddressEnv = "USERCENTER_GRPC_ADDR"
	iamTokenProbeEnabledEnv        = "RUN_IAM_TOKEN_PROBE"
	iamTokenProbeAddressEnv        = "IAM_GRPC_ADDR"
	userCenterTokenProbeMobile     = "18048530227"
	userCenterTokenProbeCC         = int32(86)
)

// TestUserCenterGetUserByMobileWithToken is an opt-in integration probe. It
// verifies the token exchange needed by OA login without exposing the token.
func TestUserCenterGetUserByMobileWithToken(t *testing.T) {
	if os.Getenv(userCenterTokenProbeEnabledEnv) != "1" {
		t.Skip("set RUN_USERCENTER_TOKEN_PROBE=1 to run the UserCenter integration probe")
	}

	connection := dialProbe(t, userCenterTokenProbeAddressEnv, "UserCenter")
	defer connection.Close()
	user := getProbeUser(t, connection)

	t.Logf(
		"UserCenter probe succeeded: user_id_present=%t token_present=%t token_expire=%d token_end=%d",
		user.GetUserId() != "",
		user.GetToken() != "",
		user.GetTokenExpire(),
		user.GetTokenEnd(),
	)
}

// TestUserCenterTokenCompletesIAMLoginFlow verifies that the token returned by
// UserCenter can authenticate, select a tenant, and resolve access in IAM. No
// token value or tenant identity is logged.
func TestUserCenterTokenCompletesIAMLoginFlow(t *testing.T) {
	if os.Getenv(iamTokenProbeEnabledEnv) != "1" {
		t.Skip("set RUN_IAM_TOKEN_PROBE=1 to run the IAM integration probe")
	}

	userCenterConnection := dialProbe(t, userCenterTokenProbeAddressEnv, "UserCenter")
	defer userCenterConnection.Close()
	user := getProbeUser(t, userCenterConnection)

	iamConnection := dialProbe(t, iamTokenProbeAddressEnv, "IAM")
	defer iamConnection.Close()

	callCtx, cancelCall := probeCallContext()
	defer cancelCall()
	authenticated, err := iambridge.NewAuthenticationClient(iamConnection).Authenticate(
		cparam.GRPCCommonParams(callCtx),
		&iambridge.AuthenticateRequest{
			Credential: &iambridge.AuthenticateRequest_UserCenterToken{
				UserCenterToken: &iambridge.UserCenterTokenCredential{
					Subject: user.GetUserId(),
					Token:   user.GetToken(),
				},
			},
			ClientFingerprint: "oa-login-integration-probe",
		},
	)
	if err != nil {
		t.Fatalf("IAM Authenticate with UserCenter token: %v", err)
	}
	if authenticated.GetAccessToken() == "" {
		t.Fatal("IAM Authenticate returned an empty access token")
	}
	if authenticated.GetPrincipal().GetPrincipalId() == "" {
		t.Fatal("IAM Authenticate returned an empty principal ID")
	}

	tenantCtx, cancelTenant := probeCallContext()
	defer cancelTenant()
	tenants, err := iamapi.NewMembershipAdministrationServiceClient(iamConnection).ListLoginTenants(
		cparam.GRPCCommonParams(tenantCtx),
		&iamapi.ListLoginTenantsRequest{UserId: user.GetUserId()},
	)
	if err != nil {
		t.Fatalf("IAM ListLoginTenants: %v", err)
	}
	var tenant *iamapi.LoginTenant
	for _, candidate := range tenants.GetTenants() {
		if candidate != nil && candidate.GetId() != "" {
			tenant = candidate
			break
		}
	}
	if tenant == nil {
		t.Fatal("IAM ListLoginTenants returned no usable tenant")
	}

	selectCtx, cancelSelect := probeCallContext()
	defer cancelSelect()
	selectCtx = cparam.GRPCCommonParams(selectCtx)
	selectCtx = metadata.AppendToOutgoingContext(
		selectCtx,
		"authorization",
		"Bearer "+authenticated.GetAccessToken(),
	)
	selected, err := iamapi.NewAuthenticationServiceClient(iamConnection).SelectTenant(
		selectCtx,
		&iamapi.SelectTenantRequest{
			AccessToken: authenticated.GetAccessToken(),
			TenantId:    tenant.GetId(),
			Source:      "session",
		},
	)
	if err != nil {
		t.Fatalf("IAM SelectTenant: %v", err)
	}
	if selected.GetSelection() == nil || selected.GetSelection().GetTenantId() == "" {
		t.Fatal("IAM SelectTenant returned no tenant selection")
	}

	principalID := authenticated.GetPrincipal().GetPrincipalId()
	actorChain := &iamapi.ActorChain{
		InitiatorPrincipalId: principalID,
		EffectivePrincipalId: principalID,
	}
	resolveCtx, cancelResolve := probeCallContext()
	defer cancelResolve()
	resolveCtx = cparam.GRPCCommonParams(resolveCtx)
	resolveCtx = metadata.AppendToOutgoingContext(
		resolveCtx,
		"x-pg-service-id",
		"smart-photo-studio-bff",
	)
	resolved, err := iamapi.NewTenantIdentityAccessServiceClient(iamConnection).ResolveTenantContext(
		resolveCtx,
		&iamapi.ResolveTenantContextRequest{
			AccessToken: authenticated.GetAccessToken(),
			ActorChain:  actorChain,
			Selection:   selected.GetSelection(),
			RequestId:   "oa-login-integration-probe",
			TraceId:     "0123456789abcdef0123456789abcdef",
		},
	)
	if err != nil {
		t.Fatalf("IAM ResolveTenantContext: %v", err)
	}
	if resolved.GetContext() == nil || resolved.GetContext().GetOrganizationScope() == nil {
		t.Fatal("IAM ResolveTenantContext returned no organization scope")
	}

	t.Logf(
		"IAM flow probe succeeded: access_token_present=%t principal_id_present=%t expires_at_present=%t tenant_present=%t selection_present=%t scope_present=%t",
		authenticated.GetAccessToken() != "",
		authenticated.GetPrincipal().GetPrincipalId() != "",
		authenticated.GetAccessTokenExpiresAt() != nil,
		tenant != nil,
		selected.GetSelection() != nil,
		resolved.GetContext().GetOrganizationScope() != nil,
	)
}

func dialProbe(t *testing.T, addressEnv string, serviceName string) *grpc.ClientConn {
	t.Helper()
	address := os.Getenv(addressEnv)
	if address == "" {
		t.Fatalf("%s is required", addressEnv)
	}

	dialCtx, cancelDial := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelDial()
	connection, err := grpc.DialContext(
		dialCtx,
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("connect to %s: %v", serviceName, err)
	}
	return connection
}

func getProbeUser(t *testing.T, connection grpc.ClientConnInterface) *ucapi.UserWithToken {
	t.Helper()
	callCtx, cancelCall := probeCallContext()
	defer cancelCall()

	user, err := ucapi.NewUserCenterClient(connection).GetUserByMobile(
		cparam.GRPCCommonParams(callCtx),
		&ucapi.GetUserByMobileRequest{
			Mobile:    userCenterTokenProbeMobile,
			Cc:        userCenterTokenProbeCC,
			WithToken: true,
		},
	)
	if err != nil {
		t.Fatalf("GetUserByMobile(withToken=true): %v", err)
	}
	if user.GetUserId() == "" {
		t.Fatal("GetUserByMobile(withToken=true) returned an empty userId")
	}
	if user.GetToken() == "" {
		t.Fatal("GetUserByMobile(withToken=true) returned an empty token")
	}
	return user
}

func probeCallContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	return baseparam.Store(ctx, &baseparam.CommonParam{AppID: "smartPhotoStudio"}), cancel
}
