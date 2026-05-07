package main

import (
	"net/http"
)

func main() {

	mux := http.NewServeMux()
	server1 := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	fs := http.FileServer(http.Dir("."))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type:", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	})

	mux.Handle("/app/", http.StripPrefix("/app", fs))

	server1.ListenAndServe()
}
