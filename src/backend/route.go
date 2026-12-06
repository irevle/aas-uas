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

func Broadcast(port string) {
	var authC = controllers.AuthController{}
	var mux = http.NewServeMux()
	route(mux,&authC)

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
	mux.HandleFunc("POST /auth/register", authCon.Register)
	mux.HandleFunc("POST /auth/login", authCon.Login)
	mux.Handle("POST /auth/logout", middleware.Chain(authCon.Logout, middleware.RequireAuth))
	mux.Handle("GET /auth/me", middleware.Chain(authCon.Me, middleware.RequireAuth))

	mux.Handle("/build/", http.FileServer(http.Dir("public")))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "src/view/index.html")
	})
}