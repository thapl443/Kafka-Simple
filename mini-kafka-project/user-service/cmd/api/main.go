package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"user-service/internal/entry"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()
	app := fiber.New()

	// Initialize Database Connection
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize Infrastructure
	repo := entry.NewRepository(db)
	producer := entry.NewKafkaProducer(strings.Split(
		os.Getenv("KAFKA_BROKERS"),
		",",
	))

	// Initialize UseCase
	uc := entry.NewUseCase(producer, repo)

	// Initialize Delivery
	entry.NewHTTPHandler(app, uc)
	port := os.Getenv("PORT")
	log.Printf("Starting user-service on :%s...\n", port)
	log.Fatal(app.Listen(":" + port))
}
