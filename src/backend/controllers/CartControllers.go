package controllers

import (
	"net/http"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type CartController struct{}

type cartRequest struct {
	ProductID int64 `json:"product_id"`
	Qty       int   `json:"qty"`
}

type cartQtyRequest struct {
	Qty int `json:"qty"`
}

func (CartController) List(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	items, err := models.ListCartByUser(r.Context(), u.ID)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, items)
}

func (CartController) Add(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	var req cartRequest
	if !decode(w, r, &req) {
		return
	}
	if req.ProductID == 0 {
		badRequest(w, "product_id wajib diisi")
		return
	}
	if req.Qty == 0 {
		req.Qty = 1
	}
	if req.Qty < 0 {
		badRequest(w, "qty tidak boleh negatif")
		return
	}
	if _, err := models.GetProductByID(r.Context(), req.ProductID); err != nil {
		writeModelError(w, err)
		return
	}
	if err := models.AddCartItem(r.Context(), u.ID, req.ProductID, req.Qty); err != nil {
		writeModelError(w, err)
		return
	}

	items, err := models.ListCartByUser(r.Context(), u.ID)
	if err != nil {
		writeModelError(w, err)
		return
	}
	count, err := models.CountCartItems(r.Context(), u.ID)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, map[string]any{"items": items, "count": count})
}

func (CartController) Update(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	productID, err := parseID(r, "productID")
	if err != nil {
		badRequest(w, "productID tidak valid")
		return
	}
	var req cartQtyRequest
	if !decode(w, r, &req) {
		return
	}
	if req.Qty < 0 {
		badRequest(w, "qty tidak boleh negatif")
		return
	}

	var opErr error
	if req.Qty == 0 {
		opErr = models.RemoveCartItem(r.Context(), u.ID, productID)
	} else {
		opErr = models.SetCartQty(r.Context(), u.ID, productID, req.Qty)
	}
	if opErr != nil {
		writeModelError(w, opErr)
		return
	}

	items, err := models.ListCartByUser(r.Context(), u.ID)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, items)
}

func (CartController) Remove(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}
	productID, err := parseID(r, "productID")
	if err != nil {
		badRequest(w, "productID tidak valid")
		return
	}
	if err := models.RemoveCartItem(r.Context(), u.ID, productID); err != nil {
		writeModelError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
