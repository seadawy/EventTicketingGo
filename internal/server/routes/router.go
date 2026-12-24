package server

import (
	"log"
	"net/http"
)

func NewRouter() http.Handler {
	router := http.NewServeMux()

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("It's alive")

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("It's alive"))
	})

	return router
}
