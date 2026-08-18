// Package ipfilter implemented IP address filtering,
// intercepting the ip address of the request from the client and
// only allowing the configured ip segment request.
package ipfilter

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"

	ip2 "github.com/pinguo-icc/go-base/v2/ip"
)

var defaultFilter = &IPFilter{}

// filterFunc adapter kratos http.HandleFunc.
type filterFunc = func(http.Handler) http.Handler

type IPFilter struct {
	ips     map[string][]net.IP
	ipCIDRs map[string][]*net.IPNet
}

// IsInIPS 判断ip是否在配置列表中
func (ipf *IPFilter) IsInIPS(mark string, ip net.IP) bool {
	if vv, has := ipf.ipCIDRs[mark]; has && len(vv) > 0 {
		for _, cidr := range vv {
			if cidr.Contains(ip) {
				return true
			}
		}
	}

	if vv, has := ipf.ips[mark]; has && len(vv) > 0 {
		for _, netIP := range vv {
			if ip.Equal(netIP) {
				return true
			}
		}
	}

	return false
}

// FilterFunc 返回IP过滤的拦截器，根据传入的mark标识进行IP过滤.
func (ipf *IPFilter) FilterFunc(mark string) filterFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ipAddress := ip2.GetHttpRequestClientIP(r)
			if ipAddress == "" {
				fmt.Println("can't get ip address", ipAddress, r.RequestURI, r.Method)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write(buildErrorResult(http.StatusForbidden, "can't get ip address"))

				return
			}

			ip := net.ParseIP(ipAddress)
			if ipf.IsInIPS(mark, ip) {
				fmt.Println("ip filter passed", r.RequestURI, r.Method)
				next.ServeHTTP(w, r)
			} else {
				fmt.Println("access deny", ipAddress, r.RequestURI, r.Method)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write(buildErrorResult(http.StatusForbidden, "access deny"))
			}
		})
	}
}

// New 创建一个新的ipfilter, 可用作依赖注入初始化
func New(cfg *IPFilterConfig) *IPFilter {
	if cfg == nil || len(cfg.IPS) == 0 {
		return &IPFilter{}
	}

	ips := make(map[string][]net.IP, 0)
	ipCIDRS := make(map[string][]*net.IPNet, 0)
	for k, v := range cfg.IPS {
		ips[k] = make([]net.IP, 0)
		ipCIDRS[k] = make([]*net.IPNet, 0)

		for _, vv := range v {
			_, cidr, err := net.ParseCIDR(vv)
			if err == nil {
				ipCIDRS[k] = append(ipCIDRS[k], cidr)

				continue
			}

			if netIP := net.ParseIP(vv); netIP != nil {
				ips[k] = append(ips[k], netIP)
			}
		}
	}

	return &IPFilter{
		ips:     ips,
		ipCIDRs: ipCIDRS,
	}
}

// Init 初始化默认IPFilter。
// 在程序入口调用初始化接口：ipfilter.Init(cfg)
// 后续调用直接使用 ipfilter.Do("mark")
func Init(cfg *IPFilterConfig) {
	defaultFilter = New(cfg)
}

// Do 返回IP过滤的拦截器，根据传入的mark标识进行IP过滤.
// 如果mark值为空，则不执行ip过滤。mark 为IPFilterConfig 配置ips的key.
func Do(mark string) filterFunc {
	return defaultFilter.FilterFunc(mark)
}

// GetIPAddress 根据请求体获取请求者真实ip地址
// 应该使用ip包里的方法，但其它应用有调用，暂时保留,但真实逻辑转发到ip包
func GetIPAddress(r *http.Request) string {
	return ip2.GetHttpRequestClientIP(r)
}

func buildErrorResult(code int, message string) []byte {
	ers := struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}{
		Code:    code,
		Message: message,
	}
	buf, _ := json.Marshal(ers)

	return buf
}
