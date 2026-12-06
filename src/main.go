package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"aas-uas/src/backend/controllers"
	"aas-uas/src/backend/middleware"
	"aas-uas/src/backend/models"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("warning: .env tidak ditemukan, memakai environment sistem")
	}
	for _, k := range []string{"DB_USER", "DB_PSWD", "DB_HOST", "DB_PORT", "DB_NAME", "JWT_SECRET"} {
		if os.Getenv(k) == "" {
			log.Fatalf("environment %s belum di-set", k)
		}
	}

	models.ConnectDb()

	authC := controllers.AuthController{}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/auth/register", authC.Register)
	mux.HandleFunc("POST /api/auth/login", authC.Login)
	mux.Handle("POST /api/auth/logout", middleware.Chain(authC.Logout, middleware.RequireAuth))
	mux.Handle("GET /api/auth/me", middleware.Chain(authC.Me, middleware.RequireAuth))

	// hasil `npm run build` (public/build/js/app.js, public/build/css/style.css)
	mux.Handle("/build/", http.FileServer(http.Dir("public")))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "src/view/index.html")
	})

	port := os.Getenv("PORT")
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
