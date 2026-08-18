package v2

import (
	"testing"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/conf"
)

func testEmailMobileResolver() *EmailMobileResolver {
	return NewEmailMobileResolver(&conf.OALogin{
		EmailMobileMappings: []conf.EmailMobileMapping{
			{Email: "cookie@example.com", Mobile: "18008008005"},
		},
	})
}

func TestEmailMobileResolverNormalizesEmail(t *testing.T) {
	resolver := NewEmailMobileResolver(&conf.OALogin{
		EmailMobileMappings: []conf.EmailMobileMapping{
			{Email: " User@Camera360.com ", Mobile: " 18008008005 "},
		},
	})

	mobile, ok := resolver.Resolve(" user@camera360.COM ")
	if !ok || mobile != "18008008005" {
		t.Fatalf("Resolve() = %q, %v", mobile, ok)
	}
}

func TestEmailMobileResolverRejectsUnknownEmail(t *testing.T) {
	resolver := NewEmailMobileResolver(nil)
	if mobile, ok := resolver.Resolve("unknown@example.com"); ok || mobile != "" {
		t.Fatalf("Resolve() = %q, %v", mobile, ok)
	}
}
