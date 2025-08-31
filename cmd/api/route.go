package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func createRoutes() *chi.Mux {
	r := chi.NewRouter()
	r.Get("/get", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "missing key", http.StatusBadRequest)
			return
		}

		fmt.Fprintf(w, "Get key: %s", key)
	})

	r.Post("/set", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		val := r.URL.Query().Get("val")
		if key == "" || val == "" {
			http.Error(w, "missing key or val", http.StatusBadRequest)
			return
		}

		fmt.Fprintf(w, "Set key %s as %s", key, val)
	})

	r.Delete("/delete", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "missing key", http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, "Delete key: %s", key)
	})

	r.Get("/stats", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Stats")
	})

	r.Get("/all", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "all")
	})

	return r
}
