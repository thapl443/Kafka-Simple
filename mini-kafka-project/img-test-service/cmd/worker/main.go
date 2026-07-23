package main

import (
	"context"
	"img-test-service/internal/esp/consumer"
	"img-test-service/internal/esp/producer"
	"img-test-service/internal/service"
	"img-test-service/internal/storage"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/joho/godotenv"
)

func startHealthServer() {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	go func() {
		log.Printf("health server listening on :%s", port)
		if err := http.ListenAndServe(":"+port, mux); err != nil {
			log.Fatal(err)
		}
	}()
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, using environment variables")
	}
	go startHealthServer()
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
	testProducer := producer.NewKafkaProducer(broker, "img-test-result")
	service := service.NewService(store, logProducer, testProducer)
	consumer := consumer.NewConsumer(broker, service)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	// Start consumers in background
	consumer.Start(ctx, &wg)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutdowning image service")
	cancel()
	wg.Wait()
	log.Println("Shutdown complete.")
}
