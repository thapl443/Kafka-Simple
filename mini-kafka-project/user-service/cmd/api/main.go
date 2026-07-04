package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"user-service/internal/entry"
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
	repo := entry.NewRepository(db)
	producer := entry.NewKafkaProducer([]string{"localhost:9092"})

	// Initialize UseCase
	uc := entry.NewUseCase(producer, repo)

	// Initialize Delivery
	entry.NewHTTPHandler(app, uc)

	log.Println("Starting user-service on :8080...")
	log.Fatal(app.Listen(":8080"))
}
