package main

import (
	"fmt"
	"net/http"
	"unit-converter/handlers"
)

func main() {
	// 1. Serve the HTML file at the root URL "/"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	http.HandleFunc("/convert", handlers.ConversionRequestHandler)

	fmt.Println("Server is starting on http://localhost:8080...")
	http.ListenAndServe(":8080", nil)
}
