package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)


func helloHandler(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprintln(w, "Hello!")
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/hello", helloHandler)

	server := &http.Server{
		Addr: ":8080",
		Handler: mux,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	err := server.ListenAndServe(); if err != nil {
		log.Fatalf("Ошибка сервера: %v", err)
	}
}
