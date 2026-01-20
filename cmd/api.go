package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/yoharsh14/ecom/internal/products"
)

// mount
func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	// A good base middleware stack
	r.Use(middleware.RequestID) // for rate limitting
	r.Use(middleware.RealIP)    // for rate limtting and analytics
	r.Use(middleware.Logger)    // logging
	r.Use(middleware.Recoverer) // recover from crashes

	// set a timeout value on the request context (ctx), that will signal
	// through ctx.Done() that the request has timed out and further
	// processing should be stopped
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all goood"))
	})
	productService :=products.NewService()
	productHandler := products.NewHandler(productService)
	r.Get("/products", productHandler.ListProducts)

	return r
}

// run
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 40,
		ReadTimeout:  time.Second * 20,
		IdleTimeout:  time.Minute * 2,
	}
	log.Printf("Server started at port %s", app.config.addr)
	return srv.ListenAndServe()
}

type application struct {
	config config
}
type config struct {
	addr string
	db   dbConfig
}

type dbConfig struct {
	dsn string // all details fro db connection
}
