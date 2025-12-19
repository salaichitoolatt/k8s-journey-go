package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("<h1>Hello Chi World!</h1>"))
	})

	log.Println("Server is running on http://127.0.0.1:3000")
	log.Fatal(http.ListenAndServe(":3000", r))
}
