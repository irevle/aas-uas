package controllers

import (
	"net/http"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type ReviewController struct{}

type reviewRequest struct {
	UsersID   int64    `json:"users_id"`
	ProductID int64    `json:"product_id"`
	Rating    *float32 `json:"rating"`
	Comment   *string  `json:"comment"`
}

type reviewUpdateRequest struct {
	Rating  *float32 `json:"rating"`
	Comment *string  `json:"comment"`
}

func (ReviewController) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePage(r)

	if r.URL.Query().Get("product_id") != "" {
		productID, err := parseID(r, "product_id")
		if err != nil {
			badRequest(w, "product_id tidak valid")
			return
		}
		reviews, err := models.ListReviewsByProduct(r.Context(), productID, limit, offset)
		if err != nil {
			writeModelError(w, err)
			return
		}
		helpers.JSON(w, http.StatusOK, reviews)
		return
	}

	reviews, err := models.ListReviews(r.Context(), limit, offset)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, reviews)
}

func (ReviewController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	rv, err := models.GetReviewByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, rv)
}

func (ReviewController) Create(w http.ResponseWriter, r *http.Request) {
	var req reviewRequest
	if !decode(w, r, &req) {
		return
	}
	if req.UsersID == 0 || req.ProductID == 0 {
		badRequest(w, "users_id dan product_id wajib diisi")
		return
	}

	id, err := models.CreateReview(r.Context(), models.Review{
		UsersID:   req.UsersID,
		ProductID: req.ProductID,
		Rating:    req.Rating,
		Comment:   req.Comment,
	})
	if err != nil {
		writeModelError(w, err)
		return
	}
	rv, err := models.GetReviewByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusCreated, rv)
}

func (ReviewController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	var req reviewUpdateRequest
	if !decode(w, r, &req) {
		return
	}
	if err := models.UpdateReview(r.Context(), models.Review{
		ID:      id,
		Rating:  req.Rating,
		Comment: req.Comment,
	}); err != nil {
		writeModelError(w, err)
		return
	}
	rv, err := models.GetReviewByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, rv)
}

func (ReviewController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	if err := models.DeleteReview(r.Context(), id); err != nil {
		writeModelError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
