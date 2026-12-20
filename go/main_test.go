package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSession(t *testing.T) {
	const origin = "https://example.com"
	a := newAuth(origin, "test-pass")
	h := a.routes()
	call := func(path, source, body string, c *http.Cookie, want int) *httptest.ResponseRecorder {
		t.Helper()
		method := "POST"
		if path == "verify" {
			method = "GET"
		}
		r := httptest.NewRequest(method, "/auth/"+path, strings.NewReader(body))
		r.Header.Set("Origin", source)
		r.Header.Set("Content-Type", "application/json")
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s: got %d, want %d", path, w.Code, want)
		}
		return w
	}
	const good = `{"password":"test-pass"}`
	call("verify", "", "", nil, 401)
	call("login", "https://other.com", good, nil, 403)
	call("login", origin, `{"password":"wrong"}`, nil, 401)
	call("login", origin, good+"{}", nil, 400)
	c := call("login", origin, good, nil, 204).Result().Cookies()[0]
	if !c.HttpOnly || !c.Secure || c.Path != "/van/" || c.MaxAge != 86400 || c.SameSite != http.SameSiteLaxMode {
		t.Fatal("cookie attributes")
	}
	call("verify", "", "", c, 204)
	call("logout", "", "", c, 403)
	d := call("logout", origin, "", c, 204).Result().Cookies()[0]
	if d.MaxAge >= 0 {
		t.Fatal("cookie not deleted")
	}
	call("verify", "", "", c, 401)
	c = call("login", origin, good, nil, 204).Result().Cookies()[0]
	for k := range a.sessions {
		a.sessions[k] = time.Now().Add(-time.Second)
	}
	call("verify", "", "", c, 401)
}
