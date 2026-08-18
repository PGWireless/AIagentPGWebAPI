package v2

import (
	"strings"

	"github.com/pinguo-icc/kratos-template-bff/internal/infrastructure/conf"
)

// EmailMobileResolver simulates the future email-to-mobile service with a
// server-owned configuration table.
type EmailMobileResolver struct {
	mappings map[string]string
}

func NewEmailMobileResolver(config *conf.OALogin) *EmailMobileResolver {
	resolver := &EmailMobileResolver{
		mappings: make(map[string]string),
	}
	if config == nil {
		return resolver
	}
	for _, mapping := range config.EmailMobileMappings {
		normalizedEmail := normalizeEmail(mapping.Email)
		mobile := strings.TrimSpace(mapping.Mobile)
		if normalizedEmail != "" && mobile != "" {
			resolver.mappings[normalizedEmail] = mobile
		}
	}
	return resolver
}

func (r *EmailMobileResolver) Resolve(email string) (string, bool) {
	if r == nil {
		return "", false
	}
	mobile, ok := r.mappings[normalizeEmail(email)]
	return mobile, ok
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
