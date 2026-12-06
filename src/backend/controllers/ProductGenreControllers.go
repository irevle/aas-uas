package controllers

import (
	"net/http"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type ProductGenreController struct{}

type productGenreRequest struct {
	GenreID int64 `json:"genre_id"`
}

func (ProductGenreController) ListGenresByProduct(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	genres, err := models.ListGenresByProduct(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, genres)
}

func (ProductGenreController) AddGenre(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	var req productGenreRequest
	if !decode(w, r, &req) {
		return
	}
	if req.GenreID == 0 {
		badRequest(w, "genre_id wajib diisi")
		return
	}
	if _, err := models.GetProductByID(r.Context(), id); err != nil {
		writeModelError(w, err)
		return
	}
	if _, err := models.GetGenreByID(r.Context(), req.GenreID); err != nil {
		writeModelError(w, err)
		return
	}
	if err := models.AddProductGenre(r.Context(), id, req.GenreID); err != nil {
		writeModelError(w, err)
		return
	}
	genres, err := models.ListGenresByProduct(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, genres)
}

func (ProductGenreController) RemoveGenre(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	genreID, err := parseID(r, "genreID")
	if err != nil {
		badRequest(w, "genreID tidak valid")
		return
	}
	if err := models.RemoveProductGenre(r.Context(), id, genreID); err != nil {
		writeModelError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (ProductGenreController) ListProductsByGenre(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	products, err := models.ListProductsByGenre(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, products)
}
