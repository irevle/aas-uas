package controllers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/middleware"
	"aas-uas/src/backend/models"
)

type AuthController struct{}

type registerRequest struct {
	Username string  `json:"username"`
	Password string  `json:"password"`
	Email    *string `json:"email"`
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (AuthController) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.Error(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 3 || len(req.Username) > 45 {
		helpers.Error(w, http.StatusBadRequest, "username harus 3-45 karakter")
		return
	}
	if len(req.Password) < 8 {
		helpers.Error(w, http.StatusBadRequest, "password minimal 8 karakter")
		return
	}
	if req.Email != nil && strings.TrimSpace(*req.Email) == "" {
		req.Email = nil
	}

	hash, err := helpers.HashPassword(req.Password)
	if err != nil {
		helpers.Error(w, http.StatusInternalServerError, "gagal memproses password")
		return
	}

	// user pertama otomatis Admin
	role := "User"
	if n, err := models.CountUsers(r.Context()); err == nil && n == 0 {
		role = "Admin"
	}

	id, err := models.CreateUser(r.Context(), req.Username, hash, req.Email, role)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			helpers.Error(w, http.StatusConflict, "username sudah dipakai")
			return
		}
		helpers.Error(w, http.StatusInternalServerError, "gagal membuat user")
		return
	}

	token, err := middleware.NewToken(id)
	if err != nil {
		helpers.Error(w, http.StatusInternalServerError, "gagal membuat sesi")
		return
	}
	middleware.SetSessionCookie(w, token)

	u, err := models.GetUserByID(r.Context(), id)
	if err != nil {
		helpers.Error(w, http.StatusInternalServerError, "gagal memuat user")
		return
	}
	helpers.JSON(w, http.StatusCreated, u)
}

func (AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := helpers.DecodeJSON(r, &req); err != nil {
		helpers.Error(w, http.StatusBadRequest, "body JSON tidak valid")
		return
	}

	u, err := models.GetUserByUsername(r.Context(), strings.TrimSpace(req.Username))
	if err != nil || !helpers.CheckPassword(u.Password, req.Password) {
		helpers.Error(w, http.StatusUnauthorized, "username atau password salah")
		return
	}

	token, err := middleware.NewToken(u.ID)
	if err != nil {
		helpers.Error(w, http.StatusInternalServerError, "gagal membuat sesi")
		return
	}
	middleware.SetSessionCookie(w, token)
	helpers.JSON(w, http.StatusOK, u)
}

func (AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	middleware.ClearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (AuthController) Me(w http.ResponseWriter, r *http.Request) {
	helpers.JSON(w, http.StatusOK, middleware.UserFrom(r.Context()))
}
