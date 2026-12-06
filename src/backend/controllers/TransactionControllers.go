package controllers

import (
	"net/http"
	"time"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type TransactionController struct{}

type transactionRequest struct {
	Payment   *string    `json:"payment"`
	Seller    int64      `json:"seller"`
	Buyer     int64      `json:"buyer"`
	ProductID int64      `json:"product_id"`
	Items     *int       `json:"items"`
	Status    *string    `json:"status"`
	Timestamp *time.Time `json:"timestamp"`
}

type transactionStatusRequest struct {
	Status *string `json:"status"`
}

func validPayment(p string) bool {
	switch p {
	case "Transfer", "COD", "Qris", "Other":
		return true
	}
	return false
}

func validTransactionStatus(s string) bool {
	return s == "Paid" || s == "Unpaid"
}

func (TransactionController) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePage(r)

	switch {
	case r.URL.Query().Get("buyer") != "":
		buyerID, err := parseID(r, "buyer")
		if err != nil {
			badRequest(w, "buyer tidak valid")
			return
		}
		list, err := models.ListTransactionsByBuyer(r.Context(), buyerID, limit, offset)
		if err != nil {
			writeModelError(w, err)
			return
		}
		helpers.JSON(w, http.StatusOK, list)

	case r.URL.Query().Get("seller") != "":
		sellerID, err := parseID(r, "seller")
		if err != nil {
			badRequest(w, "seller tidak valid")
			return
		}
		list, err := models.ListTransactionsBySeller(r.Context(), sellerID, limit, offset)
		if err != nil {
			writeModelError(w, err)
			return
		}
		helpers.JSON(w, http.StatusOK, list)

	default:
		list, err := models.ListTransactions(r.Context(), limit, offset)
		if err != nil {
			writeModelError(w, err)
			return
		}
		helpers.JSON(w, http.StatusOK, list)
	}
}

func (TransactionController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	t, err := models.GetTransactionByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, t)
}

func (TransactionController) Create(w http.ResponseWriter, r *http.Request) {
	var req transactionRequest
	if !decode(w, r, &req) {
		return
	}
	if req.Seller == 0 || req.Buyer == 0 || req.ProductID == 0 {
		badRequest(w, "seller, buyer, dan product_id wajib diisi")
		return
	}
	if req.Payment != nil && !validPayment(*req.Payment) {
		badRequest(w, "payment harus Transfer, COD, Qris, atau Other")
		return
	}
	if req.Status != nil && !validTransactionStatus(*req.Status) {
		badRequest(w, "status harus Paid atau Unpaid")
		return
	}

	id, err := models.CreateTransaction(r.Context(), models.Transaction{
		Payment:   req.Payment,
		Seller:    req.Seller,
		Buyer:     req.Buyer,
		ProductID: req.ProductID,
		Items:     req.Items,
		Status:    req.Status,
		Timestamp: req.Timestamp,
	})
	if err != nil {
		writeModelError(w, err)
		return
	}
	t, err := models.GetTransactionByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusCreated, t)
}

func (TransactionController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	var req transactionStatusRequest
	if !decode(w, r, &req) {
		return
	}
	if req.Status == nil || !validTransactionStatus(*req.Status) {
		badRequest(w, "status harus Paid atau Unpaid")
		return
	}
	if err := models.UpdateTransactionStatus(r.Context(), id, req.Status); err != nil {
		writeModelError(w, err)
		return
	}
	t, err := models.GetTransactionByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, t)
}

func (TransactionController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	if err := models.DeleteTransaction(r.Context(), id); err != nil {
		writeModelError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
