package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// Basic server
func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run server.go <server_name>")
	}
	serverName := os.Args[1]

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from server %s\n", serverName)
	})

	port := "8080"
	log.Printf("[%s] Starting server on port %s...", serverName, port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("[%s] Failed to start server: %v", serverName, err)
	}
}
