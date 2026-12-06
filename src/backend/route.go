package backend

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"aas-uas/src/backend/controllers"
	"aas-uas/src/backend/middleware"
)

func Broadcast(port string) {
	var authC = controllers.AuthController{}
	var mux = http.NewServeMux()
	route(mux, &authC)

	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("server jalan di http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	log.Println("server berhenti")
}

func route(mux *http.ServeMux, authCon *controllers.AuthController) {
	var (
		user     = controllers.UserController{}
		role     = controllers.RoleController{}
		product  = controllers.ProductController{}
		genre    = controllers.GenreController{}
		review   = controllers.ReviewController{}
		trx      = controllers.TransactionController{}
		preorder = controllers.PreorderController{}
		pivot    = controllers.ProductGenreController{}
		cart     = controllers.CartController{}
		page     = controllers.PageController{}
		api      = controllers.ApiController{}
	)

	authOnly := func(h http.HandlerFunc) http.Handler {
		return middleware.Chain(h, middleware.RequireAuth)
	}
	staffOnly := func(h http.HandlerFunc) http.Handler {
		return middleware.Chain(h, middleware.RequireAuth, middleware.RequireAnyRole("Staff", "Admin"))
	}
	adminOnly := func(h http.HandlerFunc) http.Handler {
		return middleware.Chain(h, middleware.RequireAuth, middleware.RequireAnyRole("Admin"))
	}

	// --- Halaman HTML (server-rendered template) ---
	mux.HandleFunc("GET /{$}", page.Home)
	mux.HandleFunc("GET /login", page.Login)
	mux.HandleFunc("POST /login", page.LoginSubmit)
	mux.HandleFunc("GET /logout", page.Logout)
	mux.Handle("GET /cart", middleware.Chain(page.Cart, middleware.RequireAuth))
	mux.Handle("GET /orders", middleware.Chain(page.Orders, middleware.RequireAuth))
	mux.Handle("GET /staff", middleware.Chain(page.Staff, middleware.RequireAuth, middleware.RequireAnyRole("Staff", "Admin")))
	mux.Handle("GET /admin", middleware.Chain(page.Admin, middleware.RequireAuth, middleware.RequireAnyRole("Admin")))

	// --- Auth JSON ---
	mux.HandleFunc("POST /auth/register", authCon.Register)
	mux.HandleFunc("POST /auth/login", authCon.Login)
	mux.Handle("POST /auth/logout", middleware.Chain(authCon.Logout, middleware.RequireAuth))
	mux.Handle("GET /auth/me", middleware.Chain(authCon.Me, middleware.RequireAuth))

	// --- Users & role (Admin) ---
	mux.Handle("GET /users", adminOnly(user.List))
	mux.Handle("GET /users/{id}", adminOnly(user.Get))
	mux.Handle("POST /users", adminOnly(user.Create))
	mux.Handle("PUT /users/{id}", adminOnly(user.Update))
	mux.Handle("DELETE /users/{id}", adminOnly(user.Delete))
	mux.Handle("PUT /users/{id}/role", adminOnly(user.SetRole))

	mux.Handle("GET /roles", adminOnly(role.List))
	mux.Handle("GET /roles/{id}", adminOnly(role.Get))
	mux.Handle("POST /roles", adminOnly(role.Create))
	mux.Handle("PUT /roles/{id}", adminOnly(role.Update))
	mux.Handle("DELETE /roles/{id}", adminOnly(role.Delete))

	// --- Products (baca publik; Staff/Admin boleh menambah & atur stok, edit/hapus Admin) ---
	mux.HandleFunc("GET /products", product.List)
	mux.HandleFunc("GET /products/{id}", product.Get)
	mux.Handle("POST /products", staffOnly(product.Create))
	mux.Handle("PATCH /products/{id}/stock", staffOnly(product.AdjustStock))
	mux.Handle("PUT /products/{id}", adminOnly(product.Update))
	mux.Handle("DELETE /products/{id}", adminOnly(product.Delete))

	// --- Genres (baca publik, mutasi Admin) ---
	mux.HandleFunc("GET /genres", genre.List)
	mux.HandleFunc("GET /genres/{id}", genre.Get)
	mux.Handle("POST /genres", adminOnly(genre.Create))
	mux.Handle("PUT /genres/{id}", adminOnly(genre.Update))
	mux.Handle("DELETE /genres/{id}", adminOnly(genre.Delete))

	// --- Reviews (baca publik, tulis perlu login) ---
	mux.HandleFunc("GET /reviews", review.List)
	mux.HandleFunc("GET /reviews/{id}", review.Get)
	mux.Handle("POST /reviews", authOnly(review.Create))
	mux.Handle("PUT /reviews/{id}", authOnly(review.Update))
	mux.Handle("DELETE /reviews/{id}", authOnly(review.Delete))

	// --- Transactions & preorder ---
	// Staff/Admin boleh melihat & memproses status; membuat/menghapus transaksi hanya Admin.
	mux.Handle("GET /transactions", staffOnly(trx.List))
	mux.Handle("GET /transactions/{id}", staffOnly(trx.Get))
	mux.Handle("POST /transactions", adminOnly(trx.Create))
	mux.Handle("PUT /transactions/{id}", staffOnly(trx.Update))
	mux.Handle("DELETE /transactions/{id}", adminOnly(trx.Delete))

	mux.Handle("GET /preorders", staffOnly(preorder.List))
	mux.Handle("GET /preorders/{id}", staffOnly(preorder.Get))
	mux.Handle("POST /preorders", adminOnly(preorder.Create))
	mux.Handle("PUT /preorders/{id}", staffOnly(preorder.Update))
	mux.Handle("DELETE /preorders/{id}", adminOnly(preorder.Delete))

	// --- Pivot product <-> genre (mutasi Admin) ---
	mux.HandleFunc("GET /products/{id}/genres", pivot.ListGenresByProduct)
	mux.HandleFunc("GET /genres/{id}/products", pivot.ListProductsByGenre)
	mux.Handle("POST /products/{id}/genres", adminOnly(pivot.AddGenre))
	mux.Handle("DELETE /products/{id}/genres/{genreID}", adminOnly(pivot.RemoveGenre))

	// --- Cart REST (perlu login). Memakai /carts agar tidak bentrok dengan halaman GET /cart ---
	mux.Handle("GET /carts", authOnly(cart.List))
	mux.Handle("POST /carts", authOnly(cart.Add))
	mux.Handle("PUT /carts/{productID}", authOnly(cart.Update))
	mux.Handle("DELETE /carts/{productID}", authOnly(cart.Remove))

	// --- API form-encoded untuk UI jQuery (src/view/js/index.js) ---
	mux.HandleFunc("GET /api/product", api.ProductDetail)
	mux.Handle("POST /api/review/add", authOnly(api.AddReview))
	mux.Handle("POST /api/orders/review", authOnly(api.ReviewPurchasedOrder))
	mux.Handle("POST /api/cart/add", authOnly(api.AddCart))
	mux.Handle("POST /api/cart/update", authOnly(api.UpdateCart))
	mux.Handle("POST /api/checkout", authOnly(api.Checkout))

	mux.Handle("POST /api/staff/product/add", staffOnly(api.StaffAddProduct))
	mux.Handle("POST /api/staff/stock", staffOnly(api.StaffAdjustStock))
	mux.Handle("POST /api/staff/order", staffOnly(api.StaffProcessOrder))

	mux.Handle("POST /api/admin/user/create", adminOnly(api.AdminCreateUser))
	mux.Handle("POST /api/admin/user/role", adminOnly(api.AdminSetUserRole))
	mux.Handle("POST /api/admin/genre", adminOnly(api.AdminGenre))

	// --- Static assets ---
	mux.Handle("/build/", http.FileServer(http.Dir("public")))
	mux.Handle("/asset/", http.FileServer(http.Dir("public")))
}
