package consumer

import (
	"context"
	"encoding/json"
	"image-service/internal/model/dto"
	"image-service/internal/service"
	"log"
	"sync"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	brokers []string
	service service.ImgService
}

type KafkaConsumer interface {
	Start(ctx context.Context, wg *sync.WaitGroup)
}

func NewConsumer(brokers []string, service service.ImgService) KafkaConsumer {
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
		GroupID:  "img-worker-1",
		Topic:    "img-test-result",
		MaxBytes: 10e6, // 10MB
	})
	defer reader.Close()

	log.Println("Worker (Test Response Processor) started")

	for {
		m, err := reader.ReadMessage(ctx)

		if err != nil {
			if ctx.Err() != nil {
				log.Println("Worker 1: Context canceled, shutting down...")
				return
			}
			log.Printf("Worker 1: Error reading message: %v", err)
			continue
		}

		var envelope dto.EventEnvelope
		if err := json.Unmarshal(m.Value, &envelope); err != nil {
			log.Printf("Worker: Error unmarshaling envelope: %v", err)
			continue
		}

		var req dto.KafkaPayload
		if err := json.Unmarshal(envelope.Data, &req); err != nil {
			log.Printf("Worker [TID: %s]: Error unmarshaling message data: %v", envelope.TID, err)
			continue
		}

		b, err := json.Marshal(req.Data)
		if err != nil {
			log.Printf("Worker [TID: %s]: Error unmarshaling main data: %s", envelope.TID, req.Data)
			continue
		}

		var main dto.TestTopic
		if err := json.Unmarshal(b, &main); err != nil {
			log.Printf("Worker [TID: %s]: Error unmarshaling main data: %s", envelope.TID, req.Data)
			continue
		}

		log.Printf("Worker [TID: %s]: Received request of %s for User %s", envelope.TID, main.ObjectKey, req.UserID)

		if err := c.service.UpdateTestStatus(ctx, req, main); err != nil {
			log.Printf("Worker [TID: %s]: Error Update database", envelope.TID)
			continue
		}

		log.Printf("Worker [TID: %s]: Upload success of %s for User %s", envelope.TID, main.ObjectKey, req.UserID)
	}
}
