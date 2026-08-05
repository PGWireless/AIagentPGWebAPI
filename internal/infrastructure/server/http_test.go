package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	baseparam "github.com/pinguo-icc/go-base/v2/param"
	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/conf"
)

func TestDefaultCommonParam(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		env            string
		headers        map[string]string
		wantAppID      string
		wantDataEnv    string
		wantRegion     string
		wantLanguage   string
		wantPlatform   string
		wantAppVersion string
	}{
		{
			name:           "use qa defaults",
			env:            "qa",
			wantAppID:      "smartPhotoStudio",
			wantDataEnv:    "qa",
			wantRegion:     "hz",
			wantLanguage:   "zh-hans",
			wantPlatform:   "iOS",
			wantAppVersion: "1.0",
		},
		{
			name:           "map prod environment",
			env:            "prod",
			wantAppID:      "smartPhotoStudio",
			wantDataEnv:    "prod",
			wantRegion:     "hz",
			wantLanguage:   "zh-hans",
			wantPlatform:   "iOS",
			wantAppVersion: "1.0",
		},
		{
			name:           "map other environment to dev",
			env:            "local",
			wantAppID:      "smartPhotoStudio",
			wantDataEnv:    "dev",
			wantRegion:     "hz",
			wantLanguage:   "zh-hans",
			wantPlatform:   "iOS",
			wantAppVersion: "1.0",
		},
		{
			name: "preserve overridable request common parameters",
			env:  "local",
			headers: map[string]string{
				baseparam.PGAppID:      "request-app",
				baseparam.PGDataEnv:    "request-env",
				baseparam.PGRegion:     "sg",
				baseparam.PGLanguage:   "en",
				baseparam.PGPlatform:   "Android",
				baseparam.PGAppVersion: "2.0",
			},
			wantAppID:      "request-app",
			wantDataEnv:    "dev",
			wantRegion:     "sg",
			wantLanguage:   "zh-hans",
			wantPlatform:   "iOS",
			wantAppVersion: "2.0",
		},
		{
			name: "scope overrides app id",
			env:  "qa",
			headers: map[string]string{
				baseparam.PGAppID: "request-app",
				"X-Pg-Scope":      "scope-app",
			},
			wantAppID:      "scope-app",
			wantDataEnv:    "qa",
			wantRegion:     "hz",
			wantLanguage:   "zh-hans",
			wantPlatform:   "iOS",
			wantAppVersion: "1.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := &conf.App{Name: "smart-photo-studio-bff", Env: tt.env, Region: "hz"}
			var got *baseparam.CommonParam
			handler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				got = baseparam.FromContext(r.Context())
			})
			filtered := baseparam.HTTPFilter()(defaultCommonParam(app)(handler))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}

			filtered.ServeHTTP(httptest.NewRecorder(), req)

			if got == nil {
				t.Fatal("common params are missing from context")
			}
			if got.AppID != tt.wantAppID ||
				got.DataEnv != tt.wantDataEnv ||
				got.Region != tt.wantRegion ||
				got.Language != tt.wantLanguage ||
				got.Platform != tt.wantPlatform ||
				got.AppVersion != tt.wantAppVersion {
				t.Fatalf("common params = %#v", got)
			}
		})
	}
}
