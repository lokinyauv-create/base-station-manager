package main

import "testing"

func TestIsLocalOrigin(t *testing.T) {
	for origin, want := range map[string]bool{
		"":                             true,
		"wails://wails":                true,
		"wails://wails.localhost":      true,
		"http://wails.localhost":       true,
		"http://localhost:34115":       true,
		"https://example.com":          false,
		"http://localhost.example.com": false,
		"null":                         false,
	} {
		if got := isLocalOrigin(origin); got != want {
			t.Errorf("%q: got %v, want %v", origin, got, want)
		}
	}
}
