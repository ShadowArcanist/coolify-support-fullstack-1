package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Response struct {
	Handler    string `json:"handler"`
	StatusCode int    `json:"status_code"`
	Domain     string `json:"domain"`
	Path       string `json:"path"`
	FullURL    string `json:"full_url"`
}

func handler(w http.ResponseWriter, r *http.Request) {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	host := r.Host
	fullURL := fmt.Sprintf("%s://%s%s", scheme, host, r.URL.Path)

	resp := Response{
		Handler:    "frontend",
		StatusCode: http.StatusOK,
		Domain:     host,
		Path:       r.URL.Path,
		FullURL:    fullURL,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", handler)
	http.HandleFunc("/home", handler)
	http.HandleFunc("/blog", handler)

	fmt.Printf("Frontend listening on :%s\n", port)
	http.ListenAndServe(":"+port, nil)
}
