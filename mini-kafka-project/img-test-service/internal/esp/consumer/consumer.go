package consumer

import (
	"context"
	"encoding/json"
	"img-test-service/internal/model/dto"
	"img-test-service/internal/service"
	"log"
	"sync"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	brokers []string
	service service.Service
}

func NewConsumer(brokers []string, service service.Service) *Consumer {
	return &Consumer{
		brokers: brokers,
		service: service,
	}
}

func (c *Consumer) Start(ctx context.Context, wg *sync.WaitGroup) {
	wg.Add(1)
	go c.startWorker(ctx, wg)
}

func (c *Consumer) startWorker(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		GroupID:  "test-worker-1",
		Topic:    "test-img-request",
		MaxBytes: 10e6, // 10MB
	})
	defer reader.Close()

	log.Println("Worker 1 (test image Request Processor) started")

	for {
		m, err := reader.ReadMessage(ctx)

		if err != nil {
			if ctx.Err() != nil {
				log.Println("Worker: Context canceled, shutting down...")
				return
			}
			log.Printf("Worker: Error reading message: %v", err)
			continue
		}

		var envelope dto.EventEnvelope
		if err := json.Unmarshal(m.Value, &envelope); err != nil {
			log.Printf("Worker: Error unmarshaling envelope: %v", err)
			continue
		}

		var req dto.KafkaPayloadReq
		if err := json.Unmarshal(envelope.Data, &req); err != nil {
			log.Printf("Worker [TID: %s]: Error unmarshaling message data: %v", envelope.TID, err)
			continue
		}

		log.Printf("Worker [TID: %s]: Received request of %s for User %s", envelope.TID, req.Data.ObjectKey, req.UserID)

		//throw to service
		if err := c.service.ConsumerService(ctx, req); err != nil {
			log.Printf("Worker [TID: %s]: Error unmarshaling message data: %v", envelope.TID, err)
			continue
		}
	}
}
