package entry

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
		Topic:    "erp-request-topic",
		Balancer: &kafka.LeastBytes{},
	}
	return &kafkaProducer{writer: w}
}

func (p *kafkaProducer) PublishEntryRequest(ctx context.Context, tid string, payload KafkaPayloadDTO) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	envelope := EventEnvelope{
		TID:       tid,
		EventType: "ERP_REQUEST_CREATED",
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
