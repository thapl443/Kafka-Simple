package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type EventEnvelope struct {
	TID       string          `json:"tid"`
	EventType string          `json:"event_type"`
	Data      json.RawMessage `json:"data"`
}

type KafkaPayloadReq struct {
	RequestID string    `json:"requestId"`
	Timestamp time.Time `json:"timestamp"`
	Data      TestTopic `json:"value"`
	UserID    uuid.UUID `json:"user_id"`
}

type TestTopic struct {
	ObjectKey string `json:"ObjectKey"`
	Flag      string `json:"flag"`
}

type KafkaPayload struct {
	RequestID string    `json:"requestId"`
	Timestamp time.Time `json:"timestamp"`
	Data      any       `json:"value"`
	UserID    uuid.UUID `json:"user_id"`
}

type LogTopic struct {
	ObjectKey string `json:"ObjectKey"`
	Status    string `json:"status"`
}
