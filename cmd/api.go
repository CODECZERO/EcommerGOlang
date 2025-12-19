package main

import (
	"net/http"
	"time"

	project1 "github.com/CODECZERO/project1/internal/adapters/postgresql/sqlc"
	"github.com/CODECZERO/project1/internal/product"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

// mount and run
// upper level of adding code to it
// server level application confing
type api struct {
	config config
	db     *pgx.Conn
}

//mount
//first importing net/http and create adding
//a mounting point for applicaiton and it's config func (app *api) mount() http.Handler{
//this is inside of http server and you can config it here
//like routing , middlewar ,etc

func (app *api) mount() http.Handler {

	router := chi.NewRouter()
	//middleware
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)                 //recvoer self-heal
	router.Use(middleware.RealIP)                    // aslo imp for rate limitng and tracing
	router.Use(middleware.RequestID)                 //imp for rate limiting
	router.Use(middleware.Timeout(60 * time.Second)) //request time out

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok working"))
	})

	productService := product.NewService(project1.New(app.db))
	productHandler := product.NewHandler(productService)

	router.Route("/product", func(r chi.Router) {
		r.Get("/", productHandler.ListProducts)
		r.Get("/{id}", productHandler.FindProudctById)
		r.Post("/", productHandler.CreateProduct)
	})

	//http.ListenAndServe(":8080", router)

	return router
}

// run
func (app *api) run(h http.Handler) error {
	server := &http.Server{
		Addr:         app.config.addr,
		Handler:      h,
		WriteTimeout: time.Second * 30,
		ReadTimeout:  time.Second * 10,
		IdleTimeout:  time.Minute,
	}

	return server.ListenAndServe()

}

// server config
type config struct {
	addr string
	db   dbconfig
}

// db config
type dbconfig struct {
	dsn string
}
