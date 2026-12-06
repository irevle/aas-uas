package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/models"
)

// ApiController menangani endpoint /api/* yang dipakai langsung oleh jQuery di src/view/js/index.js.
// Semua request berupa form-encoded dan response berupa JSON datar (tanpa pembungkus "data").
type ApiController struct{}

func formValue(r *http.Request, key string) string {
	return strings.TrimSpace(r.PostFormValue(key))
}

func formOptionalString(r *http.Request, key string) *string {
	v := formValue(r, key)
	if v == "" {
		return nil
	}
	return &v
}

func formInt(r *http.Request, key string) (int, error) {
	return strconv.Atoi(formValue(r, key))
}

func formInt64(r *http.Request, key string) (int64, error) {
	return strconv.ParseInt(formValue(r, key), 10, 64)
}

func validPaymentMethod(payment string) bool {
	for _, p := range paymentMethods {
		if p == payment {
			return true
		}
	}
	return false
}

// ProductDetail menangani GET /api/product?id=... untuk modal detail buku.
func (ApiController) ProductDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
	if err != nil || id <= 0 {
		badRequest(w, "id tidak valid")
		return
	}

	p, err := models.GetProductByID(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}
	reviews, err := models.ListReviewsWithUserByProduct(r.Context(), id)
	if err != nil {
		writeModelError(w, err)
		return
	}

	helpers.JSONRaw(w, http.StatusOK, map[string]any{
		"product": p,
		"reviews": reviews,
	})
}

// AddReview menangani POST /api/review/add.
func (ApiController) AddReview(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}

	productID, err := formInt64(r, "product_id")
	if err != nil || productID <= 0 {
		badRequest(w, "product_id tidak valid")
		return
	}
	ratingValue, err := strconv.ParseFloat(formValue(r, "rating"), 32)
	if err != nil {
		badRequest(w, "rating tidak valid")
		return
	}
	if ratingValue < 0 || ratingValue > 5 {
		badRequest(w, "rating harus antara 0 dan 5")
		return
	}
	comment := formValue(r, "comment")
	if comment == "" {
		badRequest(w, "komentar wajib diisi")
		return
	}
	if _, err := models.GetProductByID(r.Context(), productID); err != nil {
		writeModelError(w, err)
		return
	}

	rating := float32(ratingValue)
	if _, err := models.CreateReview(r.Context(), models.Review{
		UsersID:   u.ID,
		ProductID: productID,
		Rating:    &rating,
		Comment:   &comment,
	}); err != nil {
		writeModelError(w, err)
		return
	}

	helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": "Ulasan berhasil dikirim"})
}

// ReviewPurchasedOrder menangani POST /api/orders/review.
// Hanya pembeli yang transaksinya sudah Paid & selesai yang boleh mengulas,
// dan satu user hanya bisa mengulas satu produk satu kali.
func (ApiController) ReviewPurchasedOrder(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}

	orderID, err := formInt64(r, "order_id")
	if err != nil || orderID <= 0 {
		badRequest(w, "order_id tidak valid")
		return
	}
	ratingValue, err := strconv.ParseFloat(formValue(r, "rating"), 32)
	if err != nil || ratingValue < 0 || ratingValue > 5 {
		badRequest(w, "rating harus antara 0 dan 5")
		return
	}
	comment := formValue(r, "comment")
	if comment == "" {
		badRequest(w, "komentar wajib diisi")
		return
	}

	order, err := models.GetOrderByID(r.Context(), orderID)
	if err != nil {
		writeModelError(w, err)
		return
	}
	if order.BuyerID != u.ID {
		helpers.Error(w, http.StatusForbidden, "pesanan ini bukan milik Anda")
		return
	}
	if order.PayStatus != "Paid" {
		badRequest(w, "pesanan belum dibayar")
		return
	}
	if order.PreorderStatus != nil && *order.PreorderStatus != "Done" {
		badRequest(w, "pesanan belum selesai, ulasan belum bisa dikirim")
		return
	}

	reviewed, err := models.HasReview(r.Context(), u.ID, order.ProductID)
	if err != nil {
		writeModelError(w, err)
		return
	}
	if reviewed {
		helpers.Error(w, http.StatusConflict, "Anda sudah mengulas buku ini")
		return
	}

	rating := float32(ratingValue)
	if _, err := models.CreateReview(r.Context(), models.Review{
		UsersID:   u.ID,
		ProductID: order.ProductID,
		Rating:    &rating,
		Comment:   &comment,
	}); err != nil {
		writeModelError(w, err)
		return
	}

	// Rating katalog mengikuti rata-rata ulasan; kegagalan refresh tidak membatalkan ulasan.
	_ = models.RefreshProductRating(r.Context(), order.ProductID)

	helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": "Ulasan berhasil dikirim"})
}

// AddCart menangani POST /api/cart/add.
func (ApiController) AddCart(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}

	productID, err := formInt64(r, "product_id")
	if err != nil || productID <= 0 {
		badRequest(w, "product_id tidak valid")
		return
	}
	qty, err := formInt(r, "qty")
	if err != nil || formValue(r, "qty") == "" {
		qty = 1
	}
	if qty <= 0 {
		badRequest(w, "qty harus lebih dari 0")
		return
	}
	if _, err := models.GetProductByID(r.Context(), productID); err != nil {
		writeModelError(w, err)
		return
	}
	if err := models.AddCartItem(r.Context(), u.ID, productID, qty); err != nil {
		writeModelError(w, err)
		return
	}

	count, err := models.CountCartItems(r.Context(), u.ID)
	if err != nil {
		writeModelError(w, err)
		return
	}

	helpers.JSONRaw(w, http.StatusOK, map[string]any{
		"cart_count": count,
		"message":    "Buku ditambahkan ke keranjang",
	})
}

// UpdateCart menangani POST /api/cart/update (qty 0 berarti hapus).
func (ApiController) UpdateCart(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}

	productID, err := formInt64(r, "product_id")
	if err != nil || productID <= 0 {
		badRequest(w, "product_id tidak valid")
		return
	}
	qty, err := formInt(r, "qty")
	if err != nil {
		badRequest(w, "qty tidak valid")
		return
	}
	if qty < 0 {
		badRequest(w, "qty tidak boleh negatif")
		return
	}

	var opErr error
	if qty == 0 {
		opErr = models.RemoveCartItem(r.Context(), u.ID, productID)
		if errors.Is(opErr, models.ErrNotFound) {
			opErr = nil // sudah tidak ada, anggap berhasil
		}
	} else {
		opErr = models.SetCartQty(r.Context(), u.ID, productID, qty)
	}
	if opErr != nil {
		writeModelError(w, opErr)
		return
	}

	helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": "Keranjang diperbarui"})
}

// Checkout menangani POST /api/checkout dengan mode "buy" atau "preorder".
func (ApiController) Checkout(w http.ResponseWriter, r *http.Request) {
	u, ok := currentUser(w, r)
	if !ok {
		return
	}

	payment := formValue(r, "payment")
	mode := formValue(r, "mode")
	if !validPaymentMethod(payment) {
		badRequest(w, "metode pembayaran tidak valid")
		return
	}
	if mode != "buy" && mode != "preorder" {
		badRequest(w, "mode checkout tidak valid")
		return
	}

	err := models.CheckoutCart(r.Context(), u.ID, payment, mode)
	switch {
	case errors.Is(err, models.ErrEmptyCart):
		badRequest(w, "keranjang masih kosong")
		return
	case errors.Is(err, models.ErrInsufficientStock):
		badRequest(w, err.Error())
		return
	case errors.Is(err, models.ErrInvalidAction):
		badRequest(w, "permintaan checkout tidak valid")
		return
	case err != nil:
		writeModelError(w, err)
		return
	}

	message := "Checkout berhasil, pembayaran tercatat lunas"
	if mode == "preorder" {
		message = "Preorder berhasil dibuat, menunggu konfirmasi pegawai"
	}
	helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": message})
}

// StaffAddProduct menangani POST /api/staff/product/add.
func (ApiController) StaffAddProduct(w http.ResponseWriter, r *http.Request) {
	name := formValue(r, "name")
	if name == "" {
		badRequest(w, "judul buku wajib diisi")
		return
	}
	price, err := formInt64(r, "price")
	if err != nil || price < 0 {
		badRequest(w, "harga tidak valid")
		return
	}
	stock, err := formInt(r, "stock")
	if err != nil || stock < 0 {
		badRequest(w, "stok tidak valid")
		return
	}

	var genreID int64
	if genreName := formValue(r, "genre"); genreName != "" {
		genre, err := models.GetGenreByName(r.Context(), genreName)
		switch {
		case err == nil:
			genreID = genre.ID
		case errors.Is(err, models.ErrNotFound):
			genreID, err = models.CreateGenre(r.Context(), &genreName)
			if err != nil {
				writeModelError(w, err)
				return
			}
		default:
			writeModelError(w, err)
			return
		}
	}

	id, err := models.CreateProduct(r.Context(), models.Product{
		Name:        name,
		Author:      formOptionalString(r, "author"),
		Stock:       stock,
		Price:       price,
		Thumbnail:   formOptionalString(r, "thumbnail"),
		Description: formOptionalString(r, "description"),
	})
	if err != nil {
		writeModelError(w, err)
		return
	}
	if genreID > 0 {
		if err := models.AddProductGenre(r.Context(), id, genreID); err != nil {
			writeModelError(w, err)
			return
		}
	}

	helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": "Buku berhasil ditambahkan"})
}

// StaffAdjustStock menangani POST /api/staff/stock.
func (ApiController) StaffAdjustStock(w http.ResponseWriter, r *http.Request) {
	productID, err := formInt64(r, "product_id")
	if err != nil || productID <= 0 {
		badRequest(w, "product_id tidak valid")
		return
	}
	delta, err := formInt(r, "delta")
	if err != nil {
		badRequest(w, "delta tidak valid")
		return
	}
	if delta == 0 {
		badRequest(w, "delta tidak boleh 0")
		return
	}

	newStock, err := models.AdjustProductStock(r.Context(), productID, delta)
	switch {
	case errors.Is(err, models.ErrInsufficientStock):
		badRequest(w, "stok tidak boleh negatif")
		return
	case err != nil:
		writeModelError(w, err)
		return
	}

	helpers.JSONRaw(w, http.StatusOK, map[string]any{
		"new_stock": newStock,
		"message":   "Stok berhasil diperbarui",
	})
}

// StaffProcessOrder menangani POST /api/staff/order (approve/cancel preorder).
func (ApiController) StaffProcessOrder(w http.ResponseWriter, r *http.Request) {
	transactionID, err := formInt64(r, "order_id")
	if err != nil || transactionID <= 0 {
		badRequest(w, "order_id tidak valid")
		return
	}
	action := formValue(r, "action")

	err = models.ProcessPreorder(r.Context(), transactionID, action)
	switch {
	case errors.Is(err, models.ErrNotFound):
		helpers.Error(w, http.StatusNotFound, "pesanan tidak ditemukan")
		return
	case errors.Is(err, models.ErrInsufficientStock):
		badRequest(w, err.Error())
		return
	case errors.Is(err, models.ErrInvalidAction):
		badRequest(w, "pesanan sudah diproses atau aksi tidak valid")
		return
	case err != nil:
		writeModelError(w, err)
		return
	}

	message := "Pesanan berhasil disetujui"
	if action == "cancel" {
		message = "Pesanan dibatalkan"
	}
	helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": message})
}

// AdminCreateUser menangani POST /api/admin/user/create.
func (ApiController) AdminCreateUser(w http.ResponseWriter, r *http.Request) {
	username := formValue(r, "username")
	if len(username) < 3 || len(username) > 45 {
		badRequest(w, "username harus 3-45 karakter")
		return
	}
	password := r.PostFormValue("password")
	if len(password) < 3 {
		badRequest(w, "password minimal 3 karakter")
		return
	}
	role := formValue(r, "role")
	if role == "" {
		role = "User"
	}
	if !validRole(role) {
		badRequest(w, "role tidak valid")
		return
	}

	hash, err := helpers.HashPassword(password)
	if err != nil {
		helpers.Error(w, http.StatusInternalServerError, "gagal memproses password")
		return
	}

	if _, err := models.CreateUser(r.Context(), username, hash, formOptionalString(r, "email"), role); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			helpers.Error(w, http.StatusConflict, "username sudah dipakai")
			return
		}
		writeModelError(w, err)
		return
	}

	helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": "Akun berhasil dibuat"})
}

// AdminSetUserRole menangani POST /api/admin/user/role.
func (ApiController) AdminSetUserRole(w http.ResponseWriter, r *http.Request) {
	userID, err := formInt64(r, "user_id")
	if err != nil || userID <= 0 {
		badRequest(w, "user_id tidak valid")
		return
	}
	role := formValue(r, "role")
	if !validRole(role) {
		badRequest(w, "role tidak valid")
		return
	}
	if _, err := models.GetUserByID(r.Context(), userID); err != nil {
		writeModelError(w, err)
		return
	}
	if err := models.UpsertRole(r.Context(), userID, role); err != nil {
		writeModelError(w, err)
		return
	}

	helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": "Role berhasil diperbarui"})
}

// AdminGenre menangani POST /api/admin/genre (tambah, atau hapus bila action=delete).
func (ApiController) AdminGenre(w http.ResponseWriter, r *http.Request) {
	if formValue(r, "action") == "delete" {
		id, err := formInt64(r, "id")
		if err != nil || id <= 0 {
			badRequest(w, "id tidak valid")
			return
		}
		if err := models.DeleteGenre(r.Context(), id); err != nil {
			writeModelError(w, err)
			return
		}
		helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": "Genre berhasil dihapus"})
		return
	}

	name := formValue(r, "name")
	if name == "" {
		badRequest(w, "nama genre wajib diisi")
		return
	}
	if _, err := models.GetGenreByName(r.Context(), name); err == nil {
		helpers.Error(w, http.StatusConflict, "genre sudah ada")
		return
	} else if !errors.Is(err, models.ErrNotFound) {
		writeModelError(w, err)
		return
	}
	if _, err := models.CreateGenre(r.Context(), &name); err != nil {
		writeModelError(w, err)
		return
	}

	helpers.JSONRaw(w, http.StatusOK, map[string]string{"message": "Genre berhasil ditambahkan"})
}
