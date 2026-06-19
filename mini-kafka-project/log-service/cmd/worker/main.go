package main

import (
	"context"
	"log"
	"log-service/internal/esp"
	"log-service/internal/repo"
	"log-service/internal/service"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	brokers := []string{"localhost:9092"}
	dsn := "host=localhost user=user password=password dbname=minikafka port=5433 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	repo := repo.NewRepo(db)

	service := service.NewService(repo)
	consumer := esp.NewConsumer(brokers, service)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup

	// Start consumers in background
	consumer.Start(ctx, &wg)

	log.Println("log-service workers started...")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutdowning image service")
	cancel()
	wg.Wait()
	log.Println("Shutdown complete.")
}
