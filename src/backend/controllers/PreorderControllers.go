package controllers

import (
	"net/http"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type PreorderController struct{}

type preorderRequest struct {
	TransactionID int64   `json:"transaction_id"`
	Status        *string `json:"status"`
}

type preorderStatusRequest struct {
	Status *string `json:"status"`
}

func validPreorderStatus(s string) bool {
	return s == "Waiting" || s == "Canceled" || s == "Done"
}

func (PreorderController) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePage(r)

	if r.URL.Query().Get("transaction_id") != "" {
		transactionID, err := parseID(r, "transaction_id")
		if err != nil {
			badRequest(w, "transaction_id tidak valid")
			return
		}
		p, err := models.GetPreorderByTransactionID(r.Context(), transactionID)
		if err != nil {
			writeModelError(w, err)
			return
		}
		helpers.JSON(w, http.StatusOK, p)
		return
	}

	list, err := models.ListPreorders(r.Context(), limit, offset)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, list)
}

func (PreorderController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	p, err := models.GetPreorderByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, p)
}

func (PreorderController) Create(w http.ResponseWriter, r *http.Request) {
	var req preorderRequest
	if !decode(w, r, &req) {
		return
	}
	if req.TransactionID == 0 {
		badRequest(w, "transaction_id wajib diisi")
		return
	}
	if req.Status != nil && !validPreorderStatus(*req.Status) {
		badRequest(w, "status harus Waiting, Canceled, atau Done")
		return
	}

	id, err := models.CreatePreorder(r.Context(), req.TransactionID, req.Status)
	if err != nil {
		writeModelError(w, err)
		return
	}
	p, err := models.GetPreorderByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusCreated, p)
}

func (PreorderController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	var req preorderStatusRequest
	if !decode(w, r, &req) {
		return
	}
	if req.Status == nil || !validPreorderStatus(*req.Status) {
		badRequest(w, "status harus Waiting, Canceled, atau Done")
		return
	}
	if err := models.UpdatePreorderStatus(r.Context(), id, req.Status); err != nil {
		writeModelError(w, err)
		return
	}
	p, err := models.GetPreorderByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, p)
}

func (PreorderController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	if err := models.DeletePreorder(r.Context(), id); err != nil {
		writeModelError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
