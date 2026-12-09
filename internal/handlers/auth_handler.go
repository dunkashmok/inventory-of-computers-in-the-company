package handlers

import (
	"net/http"
	"inventory/internal/repo"
	"inventory/internal/views"
	"github.com/gorilla/sessions"
	"golang.org/x/crypto/bcrypt"
)

const sessionName = "inventory-session"

type AuthHandler struct {
	userRepo *repo.UserRepo
	store    *sessions.CookieStore
}

func NewAuthHandler(userRepo *repo.UserRepo, store *sessions.CookieStore) *AuthHandler {
	return &AuthHandler{userRepo: userRepo, store: store}
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.Login("").Render(r.Context(), w)
}

func (h *AuthHandler) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	username := r.FormValue("username")
	password := r.FormValue("password")

	user, err := h.userRepo.GetByUsername(r.Context(), username)
	if err != nil || user == nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		views.Login("Неверный логин или пароль").Render(r.Context(), w)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		views.Login("Неверный логин или пароль").Render(r.Context(), w)
		return
	}

	session, _ := h.store.Get(r, sessionName)
	session.Values["user_id"] = user.ID
	session.Values["role"] = user.Role
	session.Values["username"] = user.Username
	session.Save(r, w)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	session, _ := h.store.Get(r, sessionName)
	session.Options.MaxAge = -1
	session.Save(r, w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}