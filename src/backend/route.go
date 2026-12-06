package backend

import (
	"aas-uas/src/backend/controllers"
	"aas-uas/src/backend/middleware"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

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
	authOnly := func(h http.HandlerFunc) http.Handler {
		return middleware.Chain(h, middleware.RequireAuth)
	}
	staffOnly := func(h http.HandlerFunc) http.Handler {
		return middleware.Chain(h, middleware.RequireAuth, middleware.RequireAnyRole("Staff", "Admin"))
	}
	adminOnly := func(h http.HandlerFunc) http.Handler {
		return middleware.Chain(h, middleware.RequireAuth, middleware.RequireAnyRole("Admin"))
	}

	// Auth JSON
	mux.HandleFunc("POST /auth/register", authCon.Register)
	mux.HandleFunc("POST /auth/login", authCon.Login)
	mux.Handle("POST /auth/logout", middleware.Chain(authCon.Logout, middleware.RequireAuth))
	mux.Handle("GET /auth/me", middleware.Chain(authCon.Me, middleware.RequireAuth))

	// Users & role (Admin)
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

	// Products (baca publik, mutasi Staff/Admin)
	mux.HandleFunc("GET /products", product.List)
	mux.HandleFunc("GET /products/{id}", product.Get)
	mux.Handle("POST /products", staffOnly(product.Create))
	mux.Handle("PUT /products/{id}", staffOnly(product.Update))
	mux.Handle("DELETE /products/{id}", staffOnly(product.Delete))

	// Genres (baca publik, mutasi Staff/Admin)
	mux.HandleFunc("GET /genres", genre.List)
	mux.HandleFunc("GET /genres/{id}", genre.Get)
	mux.Handle("POST /genres", staffOnly(genre.Create))
	mux.Handle("PUT /genres/{id}", staffOnly(genre.Update))
	mux.Handle("DELETE /genres/{id}", staffOnly(genre.Delete))

	// Reviews (baca publik, tulis perlu login)
	mux.HandleFunc("GET /reviews", review.List)
	mux.HandleFunc("GET /reviews/{id}", review.Get)
	mux.Handle("POST /reviews", authOnly(review.Create))
	mux.Handle("PUT /reviews/{id}", authOnly(review.Update))
	mux.Handle("DELETE /reviews/{id}", authOnly(review.Delete))

	// Transactions & preorder (Staff/Admin)
	mux.Handle("GET /transactions", staffOnly(trx.List))
	mux.Handle("GET /transactions/{id}", staffOnly(trx.Get))
	mux.Handle("POST /transactions", staffOnly(trx.Create))
	mux.Handle("PUT /transactions/{id}", staffOnly(trx.Update))
	mux.Handle("DELETE /transactions/{id}", staffOnly(trx.Delete))

	mux.Handle("GET /preorders", staffOnly(preorder.List))
	mux.Handle("GET /preorders/{id}", staffOnly(preorder.Get))
	mux.Handle("POST /preorders", staffOnly(preorder.Create))
	mux.Handle("PUT /preorders/{id}", staffOnly(preorder.Update))
	mux.Handle("DELETE /preorders/{id}", staffOnly(preorder.Delete))

	// Pivot product <-> genre
	mux.HandleFunc("GET /products/{id}/genres", pivot.ListGenresByProduct)
	mux.HandleFunc("GET /genres/{id}/products", pivot.ListProductsByGenre)
	mux.Handle("POST /products/{id}/genres", staffOnly(pivot.AddGenre))
	mux.Handle("DELETE /products/{id}/genres/{genreID}", staffOnly(pivot.RemoveGenre))

	// Cart
	mux.Handle("GET /cart", authOnly(cart.List))
	mux.Handle("POST /cart", authOnly(cart.Add))
	mux.Handle("PUT /cart/{productID}", authOnly(cart.Update))
	mux.Handle("DELETE /cart/{productID}", authOnly(cart.Remove))

	// --- Static & halaman katalog ---
	mux.Handle("/build/", http.FileServer(http.Dir("public")))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "src/view/index.html")
	})
}
