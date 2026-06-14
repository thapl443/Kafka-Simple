package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	// Replace with actual module path from go.mod
	"erp-service/internal/registration"
)

func main() {
	app := fiber.New()

	// Initialize Database Connection
	dsn := "host=localhost user=user password=password dbname=minikafka port=5433 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize Infrastructure
	repo := registration.NewRepository(db)

	// Initialize UseCase
	regUseCase := registration.NewUseCase(repo)

	// Initialize Delivery
	registration.NewHTTPHandler(app, regUseCase)

	log.Println("Starting erp-service on :8081...")
	log.Fatal(app.Listen(":8081"))
}
