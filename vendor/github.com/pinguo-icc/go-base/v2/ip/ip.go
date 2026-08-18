package ip

import (
	"net"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

var ipV6RemoteAddrRegex, _ = regexp.Compile("^\\[(.+)\\]")

func isIpV6RemoteAddr(v string) (string, bool) {
	result := ipV6RemoteAddrRegex.FindAllStringSubmatch(v, 1)
	if len(result) > 0 && len(result[0]) == 2 {
		return result[0][1], true
	}
	return "", false
}

// GetHttpRequestClientIP 根据请求体获取请求者真实ip地址
func GetHttpRequestClientIP(r *http.Request) string {
	localIp := r.URL.Query().Get("localIp")
	if localIp != "" {
		return localIp
	}

	if ip := r.Header.Get("X-Original-Forwarded-For"); ip != "" {
		temp := strings.Split(ip, ",")
		for _, subIp := range temp {
			subIp = strings.TrimSpace(subIp)
			if IsValidIP(subIp) && !IsInnerIP(subIp) {
				return subIp
			}
		}
	}

	customIP := r.Header.Get("X-Custom-IP")
	if IsValidIP(customIP) {
		return customIP
	}

	ip := r.Header.Get("HTTP_CLIENT_IP")
	if IsValidIP(ip) {
		return ip
	}

	ip = r.Header.Get("X-Client-Ip")
	if IsValidIP(ip) {
		return ip
	}

	if ip := r.Header.Get("X-True-Ip"); ip != "" {
		return ip
	}

	ip = r.Header.Get("X-Real-Ip")
	if IsValidIP(ip) {
		return ip
	}

	clientIP := r.Header.Get("client_ip")
	if IsValidIP(clientIP) {
		return clientIP
	}

	xForwardedFor := r.Header.Get("X-Forwarded-For")
	if xForwardedFor != "" {
		parts := strings.Split(xForwardedFor, ",")
		firstIP := parts[0]
		// 兼容有一些代理最新的IP在最前面
		if IsValidIP(firstIP) && !IsInnerIP(firstIP) {
			return firstIP
		}
		for i := len(parts) - 1; i >= 0; i-- {
			ip := strings.TrimSpace(parts[i])
			if IsValidIP(ip) {
				return ip
			}
		}
	}

	remoteAddr := r.RemoteAddr
	if v6IP, ok := isIpV6RemoteAddr(remoteAddr); ok {
		return v6IP
	}
	if IsValidIP(remoteAddr) {
		idx := strings.LastIndex(remoteAddr, ":")
		if idx != -1 {
			return remoteAddr[:idx]
		}
		return remoteAddr
	}

	return ""
}

// 检查IPv6地址是否为公网地址
func isPublicIPv6(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.To16() != nil && !ip.IsGlobalUnicast() && !ip.IsLinkLocalUnicast() && !ip.IsInterfaceLocalMulticast() {
		return true
	}
	return false
}

func IsInnerIP(ip string) bool {
	if strings.Contains(ip, ":") {
		ipAddr := net.ParseIP(ip)
		if ipAddr == nil {
			return false
		}
		return isPublicIPv6(ipAddr)
	}
	if strings.HasPrefix(ip, "127.") {
		return true
	}
	if strings.HasPrefix(ip, "172.") {
		tmp := strings.Split(ip, ".")
		if len(tmp) > 1 {
			sec, _ := strconv.Atoi(tmp[1])
			if sec >= 16 && sec <= 31 {
				return true
			}
		}
		return false
	}
	return strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "192.168.")
}

func IsValidIP(ip string) bool {
	ipAddr := net.ParseIP(ip)
	return ipAddr != nil
}
