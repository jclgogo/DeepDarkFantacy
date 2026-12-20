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
	t.Setenv("PUBLIC_ORIGIN", origin)
	t.Setenv("VAN_PASSWORD", "test-pass")
	a, err := newAuth()
	if err != nil {
		t.Fatal(err)
	}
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

func TestPasswordFromEnvironment(t *testing.T) {
	t.Setenv("PUBLIC_ORIGIN", "")
	for _, value := range []string{"", "  "} {
		t.Setenv("VAN_PASSWORD", value)
		if _, err := newAuth(); err == nil {
			t.Fatal("accepted blank password")
		}
	}
	for _, password := range []string{"first", "second"} {
		t.Setenv("VAN_PASSWORD", password)
		a, err := newAuth()
		if err != nil {
			t.Fatal(err)
		}
		for _, guess := range []string{"first", "second"} {
			r := httptest.NewRequest("POST", "/auth/login", strings.NewReader(`{"password":"`+guess+`"}`))
			r.Header.Set("Origin", localOrigin)
			r.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			a.routes().ServeHTTP(w, r)
			want := http.StatusUnauthorized
			if guess == password {
				want = http.StatusNoContent
			}
			if w.Code != want {
				t.Fatalf("got %d, want %d", w.Code, want)
			}
		}
	}
}
