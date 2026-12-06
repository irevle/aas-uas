package controllers

import (
	"net/http"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type RoleController struct{}

type roleRequest struct {
	UsersID int64  `json:"users_id"`
	Role    string `json:"role"`
}

type roleUpdateRequest struct {
	Role string `json:"role"`
}

func (RoleController) List(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("users_id") != "" {
		usersID, err := parseID(r, "users_id")
		if err != nil {
			badRequest(w, "users_id tidak valid")
			return
		}
		role, err := models.GetRoleByUsersID(r.Context(), usersID)
		if err != nil {
			writeModelError(w, err)
			return
		}
		helpers.JSON(w, http.StatusOK, role)
		return
	}

	roles, err := models.ListRoles(r.Context())
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, roles)
}

func (RoleController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	role, err := models.GetRoleByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, role)
}

func (RoleController) Create(w http.ResponseWriter, r *http.Request) {
	var req roleRequest
	if !decode(w, r, &req) {
		return
	}
	if req.UsersID == 0 {
		badRequest(w, "users_id wajib diisi")
		return
	}
	if !validRole(req.Role) {
		badRequest(w, "role harus Admin, Staff, atau User")
		return
	}
	id, err := models.CreateRole(r.Context(), req.UsersID, req.Role)
	if err != nil {
		writeModelError(w, err)
		return
	}
	role, err := models.GetRoleByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusCreated, role)
}

func (RoleController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	var req roleUpdateRequest
	if !decode(w, r, &req) {
		return
	}
	if !validRole(req.Role) {
		badRequest(w, "role harus Admin, Staff, atau User")
		return
	}
	if err := models.UpdateRole(r.Context(), id, req.Role); err != nil {
		writeModelError(w, err)
		return
	}
	role, err := models.GetRoleByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, role)
}

func (RoleController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	if err := models.DeleteRole(r.Context(), id); err != nil {
		writeModelError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
