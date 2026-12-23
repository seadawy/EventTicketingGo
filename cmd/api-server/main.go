package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("faield to load environment variables")
	}

	if err := http.ListenAndServe(":"+os.Getenv("APP_PORT"), nil); err != nil {
		log.Fatal("failed to start server: ", err)
	}
}
