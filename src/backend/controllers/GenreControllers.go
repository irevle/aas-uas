package controllers

import (
	"net/http"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type GenreController struct{}

type genreRequest struct {
	Genre *string `json:"genre"`
}

func (GenreController) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePage(r)
	genres, err := models.ListGenres(r.Context(), limit, offset)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, genres)
}

func (GenreController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	g, err := models.GetGenreByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, g)
}

func (GenreController) Create(w http.ResponseWriter, r *http.Request) {
	var req genreRequest
	if !decode(w, r, &req) {
		return
	}
	req.Genre = emptyToNil(req.Genre)
	if req.Genre == nil {
		badRequest(w, "genre wajib diisi")
		return
	}
	id, err := models.CreateGenre(r.Context(), req.Genre)
	if err != nil {
		writeModelError(w, err)
		return
	}
	g, err := models.GetGenreByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusCreated, g)
}

func (GenreController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	var req genreRequest
	if !decode(w, r, &req) {
		return
	}
	req.Genre = emptyToNil(req.Genre)
	if err := models.UpdateGenre(r.Context(), id, req.Genre); err != nil {
		writeModelError(w, err)
		return
	}
	g, err := models.GetGenreByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, g)
}

func (GenreController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	if err := models.DeleteGenre(r.Context(), id); err != nil {
		writeModelError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
