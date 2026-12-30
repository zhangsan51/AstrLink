//go:build !windows && !(darwin && (amd64 || arm64))

package netproxy

import "net/url"

// On systems without a proxy reader, requests go direct in browsers; the
// browser makes them through its own proxy.
func system(*url.URL) *url.URL { return nil }
