package main

import (
	"fmt"
	"log"
	"net/http"
	"shorty/internal/database"
	"shorty/internal/handler"

	"github.com/joho/godotenv"
)

func main() {

	if err := godotenv.Load(".env"); err != nil {
		panic("Error loading .env file" + err.Error())
	}

	dbPool, err := database.Connect()
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer dbPool.Close()

	http.HandleFunc("/", handler.Home)
	http.HandleFunc("/health", handler.Health)

	fmt.Println("Server is up on port 8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}

}
