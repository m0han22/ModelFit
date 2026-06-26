package ollama

import (
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
)

// WarnIfInsecureHTTP writes a warning when baseURL uses plain HTTP to a non-loopback host
// (traffic may be observable or modified). Localhost HTTP is left quiet per MVP plan.
func WarnIfInsecureHTTP(w io.Writer, baseURL string) {
	if w == nil {
		return
	}
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		return
	}
	if !strings.EqualFold(u.Scheme, "http") {
		return
	}
	host := u.Hostname()
	if host == "" {
		return
	}
	if isLoopbackHost(host) {
		return
	}
	_, _ = fmt.Fprintf(w, "warning: Ollama host %q uses HTTP (not HTTPS); traffic is not encrypted. Prefer HTTPS for remote hosts.\n", baseURL)
}

func isLoopbackHost(host string) bool {
	h := strings.Trim(strings.ToLower(host), "[]")
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	if ip == nil {
		return false
	}
	return ip.IsLoopback()
}
