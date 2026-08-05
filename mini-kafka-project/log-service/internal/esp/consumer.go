package esp

import (
	"context"
	"encoding/json"
	"log"
	"log-service/internal/model/dto"
	"log-service/internal/service"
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
		GroupID:  "log-worker-1",
		Topic:    "log-img-request",
		MaxBytes: 10e6, // 10MB
	})
	defer reader.Close()

	log.Println("Worker 1 (Log Request Processor) started")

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

		var main dto.LogTopic
		if err := json.Unmarshal(b, &main); err != nil {
			log.Printf("Worker [TID: %s]: Error unmarshaling main data: %s", envelope.TID, req.Data)
			continue
		}

		log.Printf("Worker [TID: %s]: Received request of %s for User %s", envelope.TID, main.ObjectKey, req.UserID)
		//put to repo
		idx, err := c.service.Logging(ctx, req, main)
		if err != nil || idx == nil {
			log.Printf("Worker [TID: %s]: Error insert to database: %s", envelope.TID, err.Error())
		}

		log.Printf("Worker [TID: %s]: Success insert to database idx: %d", envelope.TID, *idx)
	}
}
