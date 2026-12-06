package controllers

import (
	"net/http"
	"strings"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type UserController struct{}

type userCreateRequest struct {
	Username string  `json:"username"`
	Password string  `json:"password"`
	Email    *string `json:"email"`
	Photo    *string `json:"photo"`
	Role     string  `json:"role"`
}

type userUpdateRequest struct {
	Email *string `json:"email"`
	Photo *string `json:"photo"`
}

type userRoleRequest struct {
	Role string `json:"role"`
}

func (UserController) List(w http.ResponseWriter, r *http.Request) {
	users, err := models.ListUsers(r.Context())
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, users)
}

func (UserController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	u, err := models.GetUserByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, u)
}

func (UserController) Create(w http.ResponseWriter, r *http.Request) {
	var req userCreateRequest
	if !decode(w, r, &req) {
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 3 || len(req.Username) > 45 {
		badRequest(w, "username harus 3-45 karakter")
		return
	}
	if len(req.Password) < 8 {
		badRequest(w, "password minimal 8 karakter")
		return
	}
	if req.Role == "" {
		req.Role = "User"
	}
	if !validRole(req.Role) {
		badRequest(w, "role harus Admin, Staff, atau User")
		return
	}
	req.Email = emptyToNil(req.Email)
	req.Photo = emptyToNil(req.Photo)

	hash, err := helpers.HashPassword(req.Password)
	if err != nil {
		helpers.Error(w, http.StatusInternalServerError, "gagal memproses password")
		return
	}

	id, err := models.CreateUser(r.Context(), req.Username, hash, req.Email, req.Role)
	if err != nil {
		writeModelError(w, err)
		return
	}
	if req.Photo != nil {
		if err := models.UpdateUser(r.Context(), id, req.Email, req.Photo); err != nil {
			writeModelError(w, err)
			return
		}
	}

	u, err := models.GetUserByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusCreated, u)
}

func (UserController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	var req userUpdateRequest
	if !decode(w, r, &req) {
		return
	}
	req.Email = emptyToNil(req.Email)
	req.Photo = emptyToNil(req.Photo)

	if err := models.UpdateUser(r.Context(), id, req.Email, req.Photo); err != nil {
		writeModelError(w, err)
		return
	}
	u, err := models.GetUserByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, u)
}

func (UserController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	if err := models.DeleteUser(r.Context(), id); err != nil {
		writeModelError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (UserController) SetRole(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	var req userRoleRequest
	if !decode(w, r, &req) {
		return
	}
	if !validRole(req.Role) {
		badRequest(w, "role harus Admin, Staff, atau User")
		return
	}
	if _, err := models.GetUserByID(r.Context(), id); err != nil {
		writeModelError(w, err)
		return
	}
	if err := models.UpsertRole(r.Context(), id, req.Role); err != nil {
		writeModelError(w, err)
		return
	}
	u, err := models.GetUserByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, u)
}
