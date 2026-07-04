package erpworker

import (
	"context"
	"encoding/json"
	"log"
	"sync"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	brokers []string
	usecase UseCase
}

func NewConsumer(brokers []string, uc UseCase) *Consumer {
	return &Consumer{
		brokers: brokers,
		usecase: uc,
	}
}

func (c *Consumer) Start(ctx context.Context, wg *sync.WaitGroup) {
	wg.Add(2)
	go c.startWorker1(ctx, wg)
	go c.startWorker2(ctx, wg)
}

// startWorker1 reads from erp-request-topic and calls ProcessERPRequest
func (c *Consumer) startWorker1(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		GroupID:  "queue-worker-1",
		Topic:    "erp-request-topic",
		MaxBytes: 10e6, // 10MB
	})
	defer reader.Close()

	log.Println("Worker 1 (ERP Request Processor) started")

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

		var envelope EventEnvelope
		if err := json.Unmarshal(m.Value, &envelope); err != nil {
			log.Printf("Worker 1: Error unmarshaling envelope: %v", err)
			continue
		}

		var req RequestMessageDTO
		if err := json.Unmarshal(envelope.Data, &req); err != nil {
			log.Printf("Worker 1 [TID: %s]: Error unmarshaling message data: %v", envelope.TID, err)
			continue
		}

		log.Printf("Worker 1 [TID: %s]: Received ERP request for User %s", envelope.TID, req.Username)
		if err := c.usecase.ProcessERPRequest(ctx, envelope.TID, req); err != nil {
			log.Printf("Worker 1 [TID: %s]: Error processing request: %v", envelope.TID, err)
		}
	}
}

// startWorker2 reads from erp-response-topic and calls ProcessERPResponse
func (c *Consumer) startWorker2(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  c.brokers,
		GroupID:  "queue-worker-2",
		Topic:    "erp-response-topic",
		MaxBytes: 10e6, // 10MB
	})
	defer reader.Close()

	log.Println("Worker 2 (ERP Response Processor / Webhook) started")

	for {
		m, err := reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				log.Println("Worker 2: Context canceled, shutting down...")
				return
			}
			log.Printf("Worker 2: Error reading message: %v", err)
			continue
		}

		var envelope EventEnvelope
		if err := json.Unmarshal(m.Value, &envelope); err != nil {
			log.Printf("Worker 2: Error unmarshaling envelope: %v", err)
			continue
		}

		var res ResponseMessageDTO
		if err := json.Unmarshal(envelope.Data, &res); err != nil {
			log.Printf("Worker 2 [TID: %s]: Error unmarshaling message data: %v", envelope.TID, err)
			continue
		}

		log.Printf("Worker 2 [TID: %s]: Received ERP response for Request ID %s with status %s", envelope.TID, res.RequestID, res.Status)
		if err := c.usecase.ProcessERPResponse(ctx, envelope.TID, res); err != nil {
			log.Printf("Worker 2 [TID: %s]: Error processing response: %v", envelope.TID, err)
		}
	}
}
