package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/middleware"
	"aas-uas/src/backend/models"
)

// parseID membaca nilai path (r.PathValue) atau query dengan nama key sebagai int64.
func parseID(r *http.Request, key string) (int64, error) {
	raw := r.PathValue(key)
	if raw == "" {
		raw = r.URL.Query().Get(key)
	}
	return strconv.ParseInt(raw, 10, 64)
}

// parsePage membaca limit & offset dari query dengan nilai default 20/0.
func parsePage(r *http.Request) (limit, offset int) {
	limit, offset = 20, 0
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= 100 {
		limit = v
	}
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	return
}

// emptyToNil mengubah pointer string kosong/whitespace menjadi nil.
func emptyToNil(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return s
}

func validRole(role string) bool {
	return role == "Admin" || role == "Staff" || role == "User"
}

func badRequest(w http.ResponseWriter, msg string) {
	helpers.Error(w, http.StatusBadRequest, msg)
}

// decode membaca body JSON ke dst; menulis respons 400 dan mengembalikan false bila gagal.
func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := helpers.DecodeJSON(r, dst); err != nil {
		helpers.Error(w, http.StatusBadRequest, "body JSON tidak valid")
		return false
	}
	return true
}

// currentUser mengambil user dari konteks; menulis 401 dan mengembalikan false bila belum login.
func currentUser(w http.ResponseWriter, r *http.Request) (*models.User, bool) {
	u := middleware.UserFrom(r.Context())
	if u == nil {
		helpers.Error(w, http.StatusUnauthorized, "belum login")
		return nil, false
	}
	return u, true
}

// writeModelError memetakan error model ke status HTTP yang sesuai.
func writeModelError(w http.ResponseWriter, err error) {
	if errors.Is(err, models.ErrNotFound) {
		helpers.Error(w, http.StatusNotFound, "data tidak ditemukan")
		return
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			helpers.Error(w, http.StatusConflict, "data sudah ada")
			return
		case "23503":
			helpers.Error(w, http.StatusConflict, "relasi tidak valid atau data masih dipakai")
			return
		}
	}
	helpers.Error(w, http.StatusInternalServerError, "terjadi kesalahan pada server")
}
