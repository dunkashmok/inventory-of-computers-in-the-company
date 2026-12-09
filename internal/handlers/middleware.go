package handlers

import (
	"context"
	"net/http"
	"github.com/gorilla/sessions"
)

type contextKey string
const userRoleKey contextKey = "userRole"

func AuthMiddleware(store *sessions.CookieStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, _ := store.Get(r, sessionName)
			if session.Values["user_id"] == nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			
			role, _ := session.Values["role"].(string)
			ctx := context.WithValue(r.Context(), userRoleKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func AdminMiddleware(store *sessions.CookieStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			session, _ := store.Get(r, sessionName)
			role, _ := session.Values["role"].(string)
			if role != "admin" {
				http.Error(w, "Доступ запрещен", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func GetRole(ctx context.Context) string {
	role, _ := ctx.Value(userRoleKey).(string)
	return role
}