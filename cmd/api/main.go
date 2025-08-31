package main

import (
	"fmt"
	"net/http"
)

const (
	serverPort = 8080
)

func main() {
	fmt.Println("server listening on port:", serverPort)
	r := createRoutes()
	http.ListenAndServe(fmt.Sprintf(":%d", serverPort), r)
}
