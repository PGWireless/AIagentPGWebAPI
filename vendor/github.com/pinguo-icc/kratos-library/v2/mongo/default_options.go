package mongo

import (
	"context"
	"strings"

	"github.com/pinguo-icc/kratos-library/v2/dscope"
)

func WithDataBaseSelectorDBPrefixScopeEnv() DatabaseSelectorOption {
	return WithDBPrefix(func(ctx context.Context) string {
		appID := dscope.AppIDFromIncomingContext(ctx)
		env := dscope.EnvFromIncomingContext(ctx)
		items := []string{}
		if appID != "" {
			items = append(items, appID)
		}
		if env != "" {
			items = append(items, env)
		}
		prefix := strings.Join(items, "_")
		if prefix == "" {
			return ""
		}

		return prefix + "_"
	})
}

func WithDataBaseSelectorDBPrefixScope() DatabaseSelectorOption {
	return WithDBPrefix(func(ctx context.Context) string {
		appID := dscope.AppIDFromIncomingContext(ctx)
		prefix := appID
		if prefix == "" {
			return ""
		}

		return prefix + "_"
	})
}

func WithCollectionSelectorCollectionPrefixScope() CollectionSelectorOption {
	return WithCollectionPrefix(func(ctx context.Context) string {
		appID := dscope.AppIDFromIncomingContext(ctx)
		prefix := appID
		if prefix == "" {
			return ""
		}

		return prefix + "_"
	})
}
