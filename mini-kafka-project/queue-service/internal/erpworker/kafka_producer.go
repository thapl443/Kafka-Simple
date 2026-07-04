package erpworker

import (
	"context"
	"encoding/json"

	"github.com/segmentio/kafka-go"
)

type kafkaProducer struct {
	writer *kafka.Writer
}

func NewKafkaProducer(brokers []string) MessagePublisher {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    "erp-response-topic",
		Balancer: &kafka.LeastBytes{},
	}
	return &kafkaProducer{writer: w}
}

func (p *kafkaProducer) PublishResponse(ctx context.Context, tid string, res ResponseMessageDTO) error {
	resBytes, err := json.Marshal(res)
	if err != nil {
		return err
	}

	envelope := EventEnvelope{
		TID:       tid,
		EventType: "ERP_RESPONSE_CREATED",
		Data:      resBytes,
	}

	envelopeBytes, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(res.RequestID),
		Value: envelopeBytes,
	})
}
