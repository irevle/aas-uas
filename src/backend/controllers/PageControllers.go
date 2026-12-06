package controllers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"

	"aas-uas/src/backend/helpers"
	"aas-uas/src/backend/middleware"
	"aas-uas/src/backend/models"
)

type PageController struct{}

var paymentMethods = []string{"Transfer", "COD", "Qris", "Other"}

// loadPageUser memuat user dari cookie sesi tanpa menggagalkan request bila belum login.
func loadPageUser(r *http.Request) *models.User {
	raw, err := middleware.SessionCookie(r)
	if err != nil {
		return nil
	}
	uid, err := middleware.ParseToken(raw)
	if err != nil {
		return nil
	}
	u, err := models.GetUserByID(r.Context(), uid)
	if err != nil {
		return nil
	}
	return u
}

func (PageController) Home(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	genre := strings.TrimSpace(r.URL.Query().Get("genre"))

	products, err := models.ListProductsWithGenres(ctx, q, genre)
	if err != nil {
		http.Error(w, "gagal memuat produk", http.StatusInternalServerError)
		return
	}
	genres, err := models.ListGenres(ctx, 100, 0)
	if err != nil {
		http.Error(w, "gagal memuat genre", http.StatusInternalServerError)
		return
	}

	data := pageData{
		Title:     "Katalog Buku",
		ActiveNav: "home",
		Query:     q,
		Genre:     genre,
		Genres:    toGenreViews(genres),
		Products:  toProductViews(products),
	}
	data.User = loadPageUser(r)
	if data.User != nil {
		data.CartCount, _ = models.CountCartItems(ctx, data.User.ID)
	}
	helpers.Render(w, "index.html", data)
}

func (PageController) Login(w http.ResponseWriter, r *http.Request) {
	if loadPageUser(r) != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	helpers.Render(w, "login.html", pageData{
		Title:    "Masuk",
		Register: r.URL.Query().Get("tab") == "register",
	})
}

func (p PageController) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		p.renderLoginError(w, r, "Form tidak valid", false)
		return
	}
	if r.PostFormValue("action") == "register" {
		p.register(w, r)
		return
	}

	ctx := r.Context()
	username := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")

	u, err := models.GetUserByUsername(ctx, username)
	if err != nil || u == nil || !helpers.CheckPassword(u.Password, password) {
		p.renderLoginError(w, r, "Username atau password salah", false)
		return
	}

	token, err := middleware.NewToken(u.ID)
	if err != nil {
		p.renderLoginError(w, r, "Gagal membuat sesi", false)
		return
	}
	middleware.SetSessionCookie(w, token)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (p PageController) register(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	username := strings.TrimSpace(r.PostFormValue("username"))
	emailRaw := strings.TrimSpace(r.PostFormValue("email"))
	password := r.PostFormValue("password")

	if len(username) < 3 || len(username) > 45 {
		p.renderLoginError(w, r, "Username harus 3-45 karakter", true)
		return
	}
	if len(password) < 8 {
		p.renderLoginError(w, r, "Password minimal 8 karakter", true)
		return
	}

	var email *string
	if emailRaw != "" {
		email = &emailRaw
	}
	hash, err := helpers.HashPassword(password)
	if err != nil {
		http.Error(w, "gagal memproses password", http.StatusInternalServerError)
		return
	}

	id, err := models.CreateUser(ctx, username, hash, email, "User")
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			p.renderLoginError(w, r, "Username sudah dipakai", true)
			return
		}
		p.renderLoginError(w, r, "Gagal mendaftar, coba lagi", true)
		return
	}

	token, err := middleware.NewToken(id)
	if err != nil {
		http.Error(w, "gagal membuat sesi", http.StatusInternalServerError)
		return
	}
	middleware.SetSessionCookie(w, token)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (p PageController) renderLoginError(w http.ResponseWriter, r *http.Request, msg string, register bool) {
	helpers.Render(w, "login.html", pageData{
		Title:    "Masuk",
		Register: register,
		Error:    msg,
	})
}

func (PageController) Logout(w http.ResponseWriter, r *http.Request) {
	middleware.ClearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (PageController) Cart(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := middleware.UserFrom(ctx)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	raw, err := models.ListCartByUser(ctx, u.ID)
	if err != nil {
		http.Error(w, "gagal memuat keranjang", http.StatusInternalServerError)
		return
	}

	var (
		items      = make([]cartItemView, 0, len(raw))
		total      int64
		outOfStock bool
	)
	for _, it := range raw {
		sub := it.Price * int64(it.Qty)
		total += sub
		if it.Qty > it.Stock {
			outOfStock = true
		}
		items = append(items, cartItemView{
			ProductID: it.ProductID,
			Name:      it.Name,
			Stock:     it.Stock,
			Price:     it.Price,
			Qty:       it.Qty,
			Subtotal:  sub,
		})
	}

	data := pageData{
		Title:         "Keranjang Belanja",
		ActiveNav:     "cart",
		User:          u,
		Items:         items,
		Total:         total,
		PaymentList:   paymentMethods,
		HasOutOfStock: outOfStock,
	}
	data.CartCount, _ = models.CountCartItems(ctx, u.ID)
	helpers.Render(w, "cart.html", data)
}

func (PageController) Orders(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := middleware.UserFrom(ctx)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	records, err := models.ListOrdersByBuyer(ctx, u.ID)
	if err != nil {
		http.Error(w, "gagal memuat pesanan", http.StatusInternalServerError)
		return
	}

	data := pageData{
		Title:     "Pesanan Saya",
		ActiveNav: "orders",
		User:      u,
		Orders:    toOrderViews(records),
	}
	data.CartCount, _ = models.CountCartItems(ctx, u.ID)
	helpers.Render(w, "orders.html", data)
}

func (PageController) Staff(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := middleware.UserFrom(ctx)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	records, err := models.ListAllOrders(ctx)
	if err != nil {
		http.Error(w, "gagal memuat pesanan", http.StatusInternalServerError)
		return
	}
	products, err := models.ListProducts(ctx, 200, 0)
	if err != nil {
		http.Error(w, "gagal memuat produk", http.StatusInternalServerError)
		return
	}
	genres, err := models.ListGenres(ctx, 100, 0)
	if err != nil {
		http.Error(w, "gagal memuat genre", http.StatusInternalServerError)
		return
	}
	summary, err := models.GetSummary(ctx)
	if err != nil {
		http.Error(w, "gagal memuat ringkasan", http.StatusInternalServerError)
		return
	}

	data := pageData{
		Title:        "Panel Pegawai",
		ActiveNav:    "staff",
		User:         u,
		Orders:       toOrderViews(records),
		Products:     toProductViewsFromProducts(products),
		Genres:       toGenreViews(genres),
		WaitingCount: int(summary.WaitingCount),
	}
	data.CartCount, _ = models.CountCartItems(ctx, u.ID)
	helpers.Render(w, "staff.html", data)
}

func (PageController) Admin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	u := middleware.UserFrom(ctx)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	records, err := models.ListAllOrders(ctx)
	if err != nil {
		http.Error(w, "gagal memuat pesanan", http.StatusInternalServerError)
		return
	}
	users, err := models.ListUsers(ctx)
	if err != nil {
		http.Error(w, "gagal memuat pengguna", http.StatusInternalServerError)
		return
	}
	genres, err := models.ListGenres(ctx, 100, 0)
	if err != nil {
		http.Error(w, "gagal memuat genre", http.StatusInternalServerError)
		return
	}
	summary, err := models.GetSummary(ctx)
	if err != nil {
		http.Error(w, "gagal memuat ringkasan", http.StatusInternalServerError)
		return
	}

	data := pageData{
		Title:     "Dashboard Admin",
		ActiveNav: "admin",
		User:      u,
		Orders:    toOrderViews(records),
		Users:     toUserViews(users),
		Genres:    toGenreViews(genres),
		Summary: summaryView{
			TotalRevenue: summary.TotalRevenue,
			PaidOrders:   summary.PaidOrders,
			WaitingCount: summary.WaitingCount,
			TotalBooks:   summary.TotalBooks,
			TotalUsers:   summary.TotalUsers,
		},
	}
	data.CartCount, _ = models.CountCartItems(ctx, u.ID)
	helpers.Render(w, "admin.html", data)
}
