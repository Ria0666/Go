//go:build !solution

package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

type contextKey string

const userKey contextKey = "user"

var ErrInvalidToken = errors.New("invalid token")

type User struct {
	Name  string
	Email string
}

type TokenChecker interface {
	CheckToken(ctx context.Context, token string) (*User, error)
}

func ContextUser(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(userKey).(*User)
	return u, ok
}

func CheckAuth(checker TokenChecker) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, hdrErr := parseAuthHeader(r.Header.Get("Authorization"))
			if hdrErr != nil {
				http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
				return
			}

			u, err := checker.CheckToken(r.Context(), token)
			if err != nil {
				if errors.Is(err, ErrInvalidToken) {
					http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
					return
				}
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}

			ctx := context.WithValue(r.Context(), userKey, u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func parseAuthHeader(h string) (string, error) {
	if h == "" {
		return "", errors.New("missing")
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(h, prefix) {
		return "", errors.New("bad format")
	}
	tok := strings.TrimSpace(h[len(prefix):])
	if tok == "" {
		return "", errors.New("empty token")
	}
	return tok, nil
}
