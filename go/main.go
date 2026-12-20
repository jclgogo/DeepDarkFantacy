package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"
)

const (
	// 本地试用口令。部署时可用 VAN_PASSWORD 覆盖。
	password    = "van1999"
	localOrigin = "http://localhost:18080"
	cookieName  = "van_session"
	lifetime    = 24 * time.Hour
)

type auth struct {
	origin   string
	secret   [32]byte
	secure   bool
	mu       sync.Mutex
	sessions map[[32]byte]time.Time
}

func newAuth(origin, pass string) *auth {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || origin != u.Scheme+"://"+u.Host || (u.Scheme != "https" && origin != localOrigin) {
		log.Fatal("PUBLIC_ORIGIN 必须是完整的 HTTPS 来源（不带路径），本地使用 " + localOrigin)
	}
	if pass == "" || (u.Scheme == "https" && pass == "van1999") {
		log.Fatal("请先修改默认口令或设置 VAN_PASSWORD")
	}
	return &auth{origin: origin, secure: u.Scheme == "https", secret: sha256.Sum256([]byte(pass)), sessions: make(map[[32]byte]time.Time)}
}

func (a *auth) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/login", a.login)
	mux.HandleFunc("POST /auth/logout", a.logout)
	mux.HandleFunc("GET /auth/verify", a.verify)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Method == http.MethodPost && r.Header.Get("Origin") != a.origin {
			w.WriteHeader(403)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func (a *auth) cookie(w http.ResponseWriter, token string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/van/", HttpOnly: true, Secure: a.secure, SameSite: http.SameSiteLaxMode, MaxAge: age})
}
func key(r *http.Request) [32]byte {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return [32]byte{}
	}
	return sha256.Sum256([]byte(c.Value))
}

func (a *auth) login(w http.ResponseWriter, r *http.Request) {
	t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if t != "application/json" {
		w.WriteHeader(415)
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	if dec.Decode(&body) != nil || dec.Decode(new(any)) != io.EOF {
		w.WriteHeader(400)
		return
	}
	guess := sha256.Sum256([]byte(body.Password))
	if subtle.ConstantTimeCompare(a.secret[:], guess[:]) != 1 {
		w.WriteHeader(401)
		return
	}

	var buf [32]byte
	rand.Read(buf[:])
	token := base64.RawURLEncoding.EncodeToString(buf[:])
	now := time.Now()
	a.mu.Lock()
	for k, until := range a.sessions {
		if !until.After(now) {
			delete(a.sessions, k)
		}
	}
	delete(a.sessions, key(r))
	a.sessions[sha256.Sum256([]byte(token))] = now.Add(lifetime)
	a.mu.Unlock()
	a.cookie(w, token, int(lifetime.Seconds()))
	w.WriteHeader(204)
}
func (a *auth) verify(w http.ResponseWriter, r *http.Request) {
	k := key(r)
	a.mu.Lock()
	until := a.sessions[k]
	a.mu.Unlock()
	if !until.After(time.Now()) {
		w.WriteHeader(401)
		return
	}
	w.WriteHeader(204)
}
func (a *auth) logout(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	delete(a.sessions, key(r))
	a.mu.Unlock()
	a.cookie(w, "", -1)
	w.WriteHeader(204)
}
func main() {
	origin := os.Getenv("PUBLIC_ORIGIN")
	if origin == "" {
		origin = localOrigin
	}
	pass := os.Getenv("VAN_PASSWORD")
	if pass == "" {
		pass = password
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	s := http.Server{Addr: addr, Handler: newAuth(origin, pass).routes(), ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(s.ListenAndServe())
}
