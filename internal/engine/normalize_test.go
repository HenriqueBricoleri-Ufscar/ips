package engine

import "testing"

func TestNormalizeURI(t *testing.T) {
	for raw, want := range map[string]string{
		"/a+b?q=a+b&x=%2B":  "/a+b?q=a b&x=+",
		"/%2e%2e/a?x=1&x=2": "/../a?x=1&x=2",
		"/%252F":            "/%2F",
		"/a%20b?x=%ZZ":      "/a b?x=%ZZ",
		"/?":                "/?",
	} {
		if got := normalizeURI(raw); got != want {
			t.Errorf("normalizeURI(%q) = %q, esperado %q", raw, got, want)
		}
	}
}
