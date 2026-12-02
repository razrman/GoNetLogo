package owner

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gonetlogo/backend/session"
	"gonetlogo/internal/auth"
)

func TestAnonymousCookieIsStableAndHttpOnly(t *testing.T) {
	var seen string
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := FromContext(r.Context())
		if !ok {
			t.Fatal("missing owner")
		}
		seen = id
		w.WriteHeader(http.StatusNoContent)
	}))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "http://localhost/", nil)
	h.ServeHTTP(rec, req)
	res := rec.Result()
	defer res.Body.Close()
	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == CookieName {
			cookie = c
		}
	}
	if cookie == nil || !cookie.HttpOnly || cookie.Secure || cookie.Value != seen || !session.ValidOwner(cookie.Value) {
		t.Fatalf("cookie %+v seen %q", cookie, seen)
	}
	if cookie.MaxAge < 300*24*60*60 {
		t.Fatalf("lifetime %d", cookie.MaxAge)
	}

	rec = httptest.NewRecorder()
	again := httptest.NewRequest(http.MethodGet, "https://gonetlogo.app.sapienexmachina.si/", nil)
	again.Header.Set("X-Forwarded-Proto", "https")
	again.AddCookie(cookie)
	h.ServeHTTP(rec, again)
	res = rec.Result()
	defer res.Body.Close()
	var refreshed *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == CookieName {
			refreshed = c
		}
	}
	if refreshed == nil || refreshed.Value != seen || !refreshed.Secure || !refreshed.HttpOnly {
		t.Fatalf("refresh %+v", refreshed)
	}
}

func TestSignedInAccountReplacesTheCookie(t *testing.T) {
	const account = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := FromContext(r.Context())
		if id != account {
			t.Fatalf("owner %q", id)
		}
	}))
	req := httptest.NewRequest(http.MethodGet, "https://example.com/", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	req.AddCookie(&http.Cookie{Name: CookieName, Value: strings.Repeat("b", 64)})
	req = req.WithContext(auth.WithIdentity(req.Context(), auth.Identity{UserID: account}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if len(rec.Result().Cookies()) != 0 {
		t.Fatalf("signed-in request set %+v", rec.Result().Cookies())
	}
}

func TestBadCookieIsReplaced(t *testing.T) {
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := FromContext(r.Context())
		if !ok || strings.Contains(id, "/") || id == "../other" {
			t.Fatalf("owner %q", id)
		}
	}))
	req := httptest.NewRequest(http.MethodGet, "http://localhost/", nil)
	req.AddCookie(&http.Cookie{Name: CookieName, Value: "../other"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !session.ValidOwner(rec.Result().Cookies()[0].Value) {
		t.Fatal(rec.Result().Cookies())
	}
}
