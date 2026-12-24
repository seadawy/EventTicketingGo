package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/seadawy/EventTicketingGo/internal/platform/database"
	server "github.com/seadawy/EventTicketingGo/internal/server/routes"
)

func main() {
	router := server.NewRouter()

	// Load Env
	if err := godotenv.Load(); err != nil {
		log.Fatal("faield to load environment variables")
	}

	// Load database connection
	dbpool, err := database.PostgresConnect()
	if err != nil {
		log.Fatal("failed to load database")
	}
	defer dbpool.Close()

	// Load Listener
	if err := http.ListenAndServe(":"+os.Getenv("APP_PORT"), router); err != nil {
		log.Fatal("failed to start server: ", err)
	}
}
