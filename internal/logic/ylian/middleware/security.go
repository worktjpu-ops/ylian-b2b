package middleware

import (
	"context"
	"net"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
)

var defaultTrustedCIDRs = []*net.IPNet{
	{ // 0.0.0.0/0 (IPv4)
		IP:   net.IP{0x0, 0x0, 0x0, 0x0},
		Mask: net.IPMask{0x0, 0x0, 0x0, 0x0},
	},
	{ // ::/0 (IPv6)
		IP:   net.IP{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
		Mask: net.IPMask{0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0, 0x0},
	},
}

var needRemoveHeaders = []string{"Proxy-Client-IP", "WL-Proxy-Client-IP", "HTTP_CLIENT_IP", "HTTP_X_FORWARDED_FOR", "X-Real-IP"}

// parseIP parse a string representation of an IP and returns a net.IP with the
// minimum byte representation or nil if input is invalid.
func parseIP(ip string) net.IP {
	parsedIP := net.ParseIP(ip)

	if ipv4 := parsedIP.To4(); ipv4 != nil {
		// return ip in a 4-byte representation
		return ipv4
	}

	// return ip in a 16-byte representation or nil
	return parsedIP
}

func (s *sMiddleware) prepareTrustedCIDRs() ([]*net.IPNet, error) {
	if s.trustedProxies == nil {
		return nil, nil
	}

	cidr := make([]*net.IPNet, 0, len(s.trustedProxies))
	for _, trustedProxy := range s.trustedProxies {
		if !strings.Contains(trustedProxy, "/") {
			ip := parseIP(trustedProxy)
			if ip == nil {
				return cidr, &net.ParseError{Type: "IP address", Text: trustedProxy}
			}

			switch len(ip) {
			case net.IPv4len:
				trustedProxy += "/32"
			case net.IPv6len:
				trustedProxy += "/128"
			}
		}
		_, cidrNet, err := net.ParseCIDR(trustedProxy)
		if err != nil {
			return cidr, err
		}
		cidr = append(cidr, cidrNet)
	}
	return cidr, nil
}

// SetTrustedProxies set a list of network origins (IPv4 addresses,
// IPv4 CIDRs, IPv6 addresses or IPv6 CIDRs) from which to trust
// request's headers that contain alternative client IP when
// `(*gin.Engine).ForwardedByClientIP` is `true`. `TrustedProxies`
// feature is enabled by default, and it also trusts all proxies
// by default. If you want to disable this feature, use
// Engine.SetTrustedProxies(nil), then Context.ClientIP() will
// return the remote address directly.
func (s *sMiddleware) SetTrustedProxies(trustedProxies []string) error {
	s.trustedProxies = trustedProxies
	return s.parseTrustedProxies()
}

// parseTrustedProxies parse Engine.trustedProxies to Engine.trustedCIDRs
func (s *sMiddleware) parseTrustedProxies() error {
	trustedCIDRs, err := s.prepareTrustedCIDRs()
	s.trustedCIDRs = trustedCIDRs
	return err
}

// isTrustedProxy will check whether the IP address is included in the trusted list according to Engine.trustedCIDRs
func (s *sMiddleware) isTrustedProxy(ip net.IP) bool {
	if s.trustedCIDRs == nil {
		return false
	}
	for _, cidr := range s.trustedCIDRs {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// validateHeader will parse X-Forwarded-For header and return the trusted client IP address
func (s *sMiddleware) validateHeader(header string) (clientIP string, valid bool) {
	if header == "" {
		return "", false
	}
	items := strings.Split(header, ",")
	for i := len(items) - 1; i >= 0; i-- {
		ipStr := strings.TrimSpace(items[i])
		ip := net.ParseIP(ipStr)
		if ip == nil {
			break
		}

		// X-Forwarded-For is appended by proxy
		// Check IPs in reverse order and stop when find untrusted proxy
		if (i == 0) || (!s.isTrustedProxy(ip)) {
			return ipStr, true
		}
	}
	return "", false
}

// StripUnsafeHeaders 去除不安全的 header
func (s *sMiddleware) StripUnsafeHeaders(ctx context.Context) ghttp.HandlerFunc {
	trustedProxies := g.Config("yinglian").MustGet(ctx, "trustedProxies").Strings()
	if len(trustedProxies) > 0 {
		err := s.SetTrustedProxies(trustedProxies)
		if err != nil {
			panic(err)
		}
	}

	return func(r *ghttp.Request) {
		realIP := r.GetRemoteIp()
		remoteIP := net.ParseIP(realIP)
		if remoteIP != nil {
			trusted := s.isTrustedProxy(remoteIP)

			if trusted && s.RemoteIPHeaders != nil {
				for _, headerName := range s.RemoteIPHeaders {
					ip, valid := s.validateHeader(r.Request.Header.Get(headerName))
					if valid {
						realIP = ip
						break
					}
				}
			}
		}

		// 去除不安全的头
		for _, header := range needRemoveHeaders {
			r.Header.Del(header)
		}
		r.Header.Set("X-Forwarded-For", realIP)
		r.Middleware.Next()
	}
}
