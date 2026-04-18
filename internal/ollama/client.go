package ollama

import (
	"crypto/tls"
	"net"
	"net/http"
	"time"
)

const defaultTimeout = 30 * time.Second

// NewHTTPClient returns an HTTP client for Ollama API calls.
// If insecureTLS is true, TLS certificate verification is disabled (suitable only for trusted test hosts).
func NewHTTPClient(insecureTLS bool) *http.Client {
	if !insecureTLS {
		return &http.Client{Timeout: defaultTimeout}
	}
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, //nolint:gosec // explicit opt-in via flag/config
		},
		DialContext: (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
	}
	return &http.Client{Timeout: defaultTimeout, Transport: tr}
}
