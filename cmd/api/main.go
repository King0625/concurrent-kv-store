package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

const (
	serverPort = 8080
)

func main() {
	fmt.Println("server listening on port:", serverPort)
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello there"))
	})

	http.ListenAndServe(fmt.Sprintf(":%d", serverPort), r)
}
