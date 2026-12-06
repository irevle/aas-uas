package middleware

import (
	"context"
	"net/http"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type ctxKey string

const userKey ctxKey = "user"

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := SessionCookie(r)
		if err != nil {
			helpers.Error(w, http.StatusUnauthorized, "belum login")
			return
		}
		uid, err := ParseToken(raw)
		if err != nil {
			helpers.Error(w, http.StatusUnauthorized, "sesi tidak valid")
			return
		}
		u, err := models.GetUserByID(r.Context(), uid)
		if err != nil {
			helpers.Error(w, http.StatusUnauthorized, "user tidak ditemukan")
			return
		}
		ctx := context.WithValue(r.Context(), userKey, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := UserFrom(r.Context())
			if u == nil || u.Role != role {
				helpers.Error(w, http.StatusForbidden, "akses ditolak")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAnyRole mengizinkan akses bila role user termasuk salah satu role yang diberikan.
func RequireAnyRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := UserFrom(r.Context())
			if u == nil {
				helpers.Error(w, http.StatusUnauthorized, "belum login")
				return
			}
			if _, ok := allowed[u.Role]; !ok {
				helpers.Error(w, http.StatusForbidden, "akses ditolak")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func UserFrom(ctx context.Context) *models.User {
	u, _ := ctx.Value(userKey).(*models.User)
	return u
}

func Chain(h http.HandlerFunc, mw ...func(http.Handler) http.Handler) http.Handler {
	var handler http.Handler = h
	for i := len(mw) - 1; i >= 0; i-- {
		handler = mw[i](handler)
	}
	return handler
}
