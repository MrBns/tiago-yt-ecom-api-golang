package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	repo "github.com/mrbns/ecom-api-course/internal/adapters/postgresql/sqlc"
	"github.com/mrbns/ecom-api-course/internal/orders"
	"github.com/mrbns/ecom-api-course/internal/products"
)

type application struct {
	config config
	db     *pgx.Conn
}

// mount
func (app *application) mount() http.Handler {

	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("all good!"))
	})

	// Products
	productService := products.NewService(repo.New(app.db))
	productsHandler := products.NewProductHandler(productService)

	r.Get("/products", productsHandler.ListProducts)

	// order
	orderService := orders.NewOrderService(repo.New(app.db), app.db)
	orderHandler := orders.NewOrderHandler(orderService)

	r.Post("/order", orderHandler.PlaceOrder)

	return r
}

// run
func (app *application) run(h http.Handler) error {
	srv := &http.Server{
		Addr:         app.config.address,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	// log
	log.Printf("Server has started successfully %v\n", srv.Addr)

	return srv.ListenAndServe()
}

type config struct {
	address string
	db      dbConfig
}

type dbConfig struct {
	dsn string
}
