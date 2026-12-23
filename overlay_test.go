package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOwnPagesOnly(t *testing.T) {
	h := ownPagesOnly(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	for _, c := range []struct {
		method, path, origin string
		want                 int
	}{
		{"POST", "/wails/runtime", "http://wails.localhost", 200},
		{"POST", "/wails/runtime", "https://streamlabs.com", 403},
		{"POST", "/wails/runtime", "null", 403},
		{"POST", "/wails/runtime", "", 403},
		{"GET", "/wails/runtime.js", "", 200},
		{"GET", "/index.html", "", 200},
	} {
		r := httptest.NewRequest(c.method, c.path, nil)
		if c.origin != "" {
			r.Header.Set("Origin", c.origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != c.want {
			t.Errorf("%s %s from %q: got %d, want %d", c.method, c.path, c.origin, w.Code, c.want)
		}
	}
}
