package main

import (
	"erp-service/internal/registration"
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()

	app := fiber.New()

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

	repo := registration.NewRepository(db)

	regUseCase := registration.NewUseCase(repo)

	registration.NewHTTPHandler(app, regUseCase)
	port := os.Getenv("PORT")
	log.Printf("Starting erp-service on :%s...\n", port)
	log.Fatal(app.Listen(":" + port))
}
