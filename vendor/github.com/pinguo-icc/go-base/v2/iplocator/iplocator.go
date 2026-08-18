// Package ipfilter provides a way to find
// the country or city of a visitor based on the visitor's IP.
// the lookup function relies on the database provided by maxmind
package iplocator

import (
	"context"
	"net"
	"net/http"

	"github.com/oschwald/maxminddb-golang"

	ip2 "github.com/pinguo-icc/go-base/v2/ip"
)

type Locator struct {
	*maxminddb.Reader
}

type ctxCountryKey struct{}

// ParseIP 通过ip解析位置信息，返回所有信息，包括多语言.
func (l *Locator) ParseIP(ip string) (Record, error) {
	netIP := net.ParseIP(ip)
	record := Record{}

	return record, l.Lookup(netIP, &record)
}

// ParseIPMonolingual 通过IP解析位置信息，并返回指定语言的信息，如果不存在指定语言的信息则默认返回英语信息.
func (l *Locator) ParseIPMonolingual(ip string, language string) (*ParseResult, error) {
	re, err := l.ParseIP(ip)
	if err != nil {
		return nil, err
	}

	return re.TransParseResult(language), nil
}

// NewLocator 创建一个ip locator.
func NewLocator(cfg *MaxMindConfig) (*Locator, error) {
	db, err := maxminddb.Open(cfg.DBFilePath)
	if err != nil {
		return nil, err
	}

	return &Locator{
		Reader: db,
	}, nil
}

// FilterWithCountry http 拦截器，在request上下文中注入根据IP解析的国家代码
func FilterWithCountry(loc *Locator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			res, err := loc.ParseIP(ip2.GetHttpRequestClientIP(r))
			if err == nil {
				r = r.WithContext(storeCountryCode(r.Context(), res.Country.ISOCode))
			}
			next.ServeHTTP(w, r)
		})
	}
}

func storeCountryCode(ctx context.Context, p string) context.Context {
	return context.WithValue(ctx, ctxCountryKey{}, p)
}

// CountryCodeFromCtx 从上下文中获取ip解析后得到的国家代码
func CountryCodeFromCtx(ctx context.Context) string {
	v := ctx.Value(ctxCountryKey{})
	if v != nil {
		return v.(string)
	}

	return ""
}

func GetClientIP(r *http.Request) string {
	return ip2.GetHttpRequestClientIP(r)
}
