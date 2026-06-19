package main

import (
	"context"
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
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Initialize Database Connection
	dsn := "host=localhost user=user password=password dbname=minikafka port=5433 sslmode=disable"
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
				"http://localhost:9090",
			)
			o.UsePathStyle = true
		},
	)

	store := storage.NewStorage(
		"test-bucket",
		s3Client,
	)

	broker := []string{"localhost:9092"}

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

	log.Println("Starting user-service on :8080...")
	log.Fatal(app.Listen(":8083"))

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutdowning image service")
	cancel()
	wg.Wait()
	log.Println("Shutdown complete.")
}
