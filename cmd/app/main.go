package main

import (
	"fmt"
	"log"
	"net/http"
	"shorty/internal/database"
	"shorty/internal/handler"
	"shorty/internal/repository"
	"shorty/internal/service"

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

	rep := repository.NewUrlRep(dbPool)
	serve := service.NewService(rep)
	sHandler := handler.NewHandler(serve)

	http.HandleFunc("/", sHandler.Redirect)
	http.HandleFunc("/shorten", sHandler.ShortenURL)
	http.HandleFunc("/health", handler.Health)

	fmt.Println("Server is up on port 8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}

}
