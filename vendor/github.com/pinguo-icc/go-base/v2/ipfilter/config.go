package ipfilter

// IPFilterConfig is the configuration for filtering client request IP addresses.
type IPFilterConfig struct {
	IPS map[string][]string `json:"ips"`
}
