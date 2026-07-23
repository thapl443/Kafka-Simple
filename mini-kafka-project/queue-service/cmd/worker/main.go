package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"queue-service/internal/erpworker"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	brokers := strings.Split(
		os.Getenv("KAFKA_BROKERS"),
		",",
	)
	erpBaseURL := os.Getenv("ERP_URL") // Assuming erp-service runs here

	// 1. Initialize Infrastructure (Kafka Producer + HTTP Clients)
	producer := erpworker.NewKafkaProducer(brokers)
	erpClient := erpworker.NewERPClient(erpBaseURL)
	webhookClient := erpworker.NewWebhookClient()

	// 2. Initialize UseCase
	uc := erpworker.NewUseCase(producer, erpClient, webhookClient)

	// 3. Initialize Delivery (Kafka Consumer)
	consumer := erpworker.NewConsumer(brokers, uc)

	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	// Start consumers in background
	consumer.Start(ctx, &wg)

	log.Println("queue-service workers started...")

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down queue-service workers...")
	cancel()  // Tell contexts to cancel
	wg.Wait() // Wait for workers to finish current message
	log.Println("Shutdown complete.")
}
