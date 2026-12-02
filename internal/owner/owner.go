// Package owner identifies who a saved model belongs to.
// A signed-in account id wins. Otherwise the browser keeps a stable
// anonymous id in a long-lived HttpOnly cookie.
package owner

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"gonetlogo/backend/session"
	"gonetlogo/internal/auth"
)

// CookieName is the anonymous browser id. It is not the sign-in cookie.
const CookieName = "gonetlogo_owner"

// lifetime matches the longest cookie lifetime common browsers keep.
const lifetime = 400 * 24 * time.Hour

type ctxKey struct{}

// WithOwner stores the person id on a request context.
func WithOwner(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, ctxKey{}, id)
}

// FromContext returns the person id middleware chose.
func FromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(ctxKey{}).(string)
	if !ok || !session.ValidOwner(id) {
		return "", false
	}
	return id, true
}

// Middleware sets the owner on the request. A signed-in account is used
// as it is. An anonymous browser gets a cookie, created on the first
// request and refreshed after that so it does not expire while in use.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ident, ok := auth.FromContext(r.Context()); ok && session.ValidOwner(ident.UserID) {
			next.ServeHTTP(w, r.WithContext(WithOwner(r.Context(), ident.UserID)))
			return
		}
		id := ""
		if c, err := r.Cookie(CookieName); err == nil && session.ValidOwner(c.Value) {
			id = c.Value
		} else {
			var err error
			id, err = newID()
			if err != nil {
				http.Error(w, "could not identify this browser", http.StatusInternalServerError)
				return
			}
		}
		http.SetCookie(w, ownerCookie(r, id))
		next.ServeHTTP(w, r.WithContext(WithOwner(r.Context(), id)))
	})
}

func newID() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func ownerCookie(r *http.Request, id string) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		Secure:   auth.RequestHTTPS(r),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(lifetime.Seconds()),
		Expires:  time.Now().Add(lifetime),
	}
}
