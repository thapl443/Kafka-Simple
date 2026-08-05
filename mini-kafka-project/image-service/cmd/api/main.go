package main

import (
	"context"
	"fmt"
	"image-service/internal/esp/consumer"
	"image-service/internal/esp/producer"
	"image-service/internal/handler"
	"image-service/internal/repo"
	"image-service/internal/route"
	"image-service/internal/service"
	"image-service/internal/storage"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, using environment variables")
	}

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
	repo := repo.NewRepository(db)

	cfg, err := config.LoadDefaultConfig(
		context.Background(),
		config.WithRegion("us-east-1"),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				os.Getenv("STORAGE_KEY"),
				os.Getenv("STORAGE_SECRET"),
				"",
			),
		),
	)

	if err != nil {
		log.Fatal(err)
	}

	s3Client := s3.NewFromConfig(
		cfg,
		func(o *s3.Options) {
			o.BaseEndpoint = aws.String(
				os.Getenv("STORAGE_ENDPOINT"),
			)
			o.UsePathStyle = true
		},
	)

	store := storage.NewStorage(
		os.Getenv("STORAGE_BUCKET"),
		s3Client,
	)

	broker := strings.Split(
		os.Getenv("KAFKA_BROKERS"),
		",",
	)

	logProducer := producer.NewKafkaProducer(broker, "log-img-request")
	testProducer := producer.NewKafkaProducer(broker, "test-img-request")
	service := service.ServiceInit(store, logProducer, testProducer, repo)
	consumer := consumer.NewConsumer(broker, service)
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowCredentials: false,
	}))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	// Start consumers in background
	consumer.Start(ctx, &wg)

	handler := handler.Init(service)

	route.Route(app, handler)
	port := os.Getenv("PORT")
	log.Printf("Starting image-service on :%s...\n", port)
	log.Fatal(app.Listen(":" + port))

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutdowning image service")
	cancel()
	wg.Wait()
	log.Println("Shutdown complete.")
}
