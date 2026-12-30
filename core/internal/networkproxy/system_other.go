//go:build !darwin && !windows

package networkproxy

import (
	"net/http"
	"net/url"
)

// Platforms without a desktop proxy store use the standard process proxy
// environment, including ALL_PROXY for SOCKS. This also supports headless use.
func resolveSystemProxy(target *url.URL) (*url.URL, error) {
	return fromSettings(environmentSettings())(&http.Request{URL: target})
}
