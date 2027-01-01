package main

import (
	"net/url"
	"strings"
)

// isLocalOrigin reports whether a websocket request comes from our own window
// (wails://…, or http://wails.localhost on Windows) or a local dev server.
// Web pages opened in a browser send their own address and are refused.
func isLocalOrigin(origin string) bool {
	if origin == "" {
		return true // not a browser
	}
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if u.Scheme == "wails" {
		return true
	}
	host := u.Hostname()
	return host == "localhost" || host == "127.0.0.1" || strings.HasSuffix(host, ".localhost")
}
