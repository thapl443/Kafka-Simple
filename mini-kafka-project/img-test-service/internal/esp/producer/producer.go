package producer

import (
	"context"
	"encoding/json"
	"img-test-service/internal/model/dto"

	"github.com/segmentio/kafka-go"
)

type kafkaProducer struct {
	writer *kafka.Writer
}

type MessagePublisher interface {
	PublishMessage(ctx context.Context, eventType string, tid string, playload dto.KafkaPayload) error
}

func NewKafkaProducer(brokers []string, topic string) MessagePublisher {
	w := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Topic:    topic,
		Balancer: &kafka.LeastBytes{},
	}
	return &kafkaProducer{writer: w}
}

func (p *kafkaProducer) PublishMessage(ctx context.Context, eventType string, tid string, payload dto.KafkaPayload) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	envelope := dto.EventEnvelope{
		TID:       tid,
		EventType: eventType,
		Data:      payloadBytes,
	}

	envelopeBytes, err := json.Marshal(envelope)
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(payload.RequestID),
		Value: envelopeBytes,
	})
}
