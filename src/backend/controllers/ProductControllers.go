package controllers

import (
	"net/http"
	"strings"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

type ProductController struct{}

type productRequest struct {
	Name        string  `json:"name"`
	Author      *string `json:"author"`
	Stock       int     `json:"stock"`
	Price       int64   `json:"price"`
	Rating      float32 `json:"rating"`
	Thumbnail   *string `json:"thumbnail"`
	Description *string `json:"description"`
	GenreID     int64   `json:"genre_id"`
}

func (ProductController) List(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePage(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))

	var genreID int64
	if r.URL.Query().Get("genre_id") != "" {
		v, err := parseID(r, "genre_id")
		if err != nil {
			badRequest(w, "genre_id tidak valid")
			return
		}
		genreID = v
	}

	products, err := models.FilterProducts(r.Context(), q, genreID, int64(limit), int64(offset))
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, products)
}

func (ProductController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	p, err := models.GetProductByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, p)
}

func (ProductController) Create(w http.ResponseWriter, r *http.Request) {
	var req productRequest
	if !decode(w, r, &req) {
		return
	}
	if !validateProduct(w, &req) {
		return
	}

	id, err := models.CreateProduct(r.Context(), models.Product{
		Name:        req.Name,
		Author:      req.Author,
		Stock:       req.Stock,
		Price:       req.Price,
		Rating:      req.Rating,
		Thumbnail:   req.Thumbnail,
		Description: req.Description,
	})
	if err != nil {
		writeModelError(w, err)
		return
	}
	if req.GenreID > 0 {
		if err := models.AddProductGenre(r.Context(), id, req.GenreID); err != nil {
			writeModelError(w, err)
			return
		}
	}

	p, err := models.GetProductByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusCreated, p)
}

func (ProductController) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	var req productRequest
	if !decode(w, r, &req) {
		return
	}
	if !validateProduct(w, &req) {
		return
	}

	if err := models.UpdateProduct(r.Context(), models.Product{
		ID:          id,
		Name:        req.Name,
		Author:      req.Author,
		Stock:       req.Stock,
		Price:       req.Price,
		Rating:      req.Rating,
		Thumbnail:   req.Thumbnail,
		Description: req.Description,
	}); err != nil {
		writeModelError(w, err)
		return
	}
	if req.GenreID > 0 {
		if err := models.AddProductGenre(r.Context(), id, req.GenreID); err != nil {
			writeModelError(w, err)
			return
		}
	}

	p, err := models.GetProductByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	helpers.JSON(w, http.StatusOK, p)
}

func (ProductController) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r, "id")
	if err != nil {
		badRequest(w, "id tidak valid")
		return
	}
	if err := models.DeleteProduct(r.Context(), id); err != nil {
		writeModelError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validateProduct(w http.ResponseWriter, req *productRequest) bool {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		badRequest(w, "name wajib diisi")
		return false
	}
	if req.Stock < 0 {
		badRequest(w, "stock tidak boleh negatif")
		return false
	}
	if req.Price < 0 {
		badRequest(w, "price tidak boleh negatif")
		return false
	}
	req.Author = emptyToNil(req.Author)
	req.Thumbnail = emptyToNil(req.Thumbnail)
	req.Description = emptyToNil(req.Description)
	return true
}
