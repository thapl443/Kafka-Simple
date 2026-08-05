package entry

import "encoding/json"

// EventEnvelope is the wrapper for all Kafka messages
type EventEnvelope struct {
	TID       string          `json:"tid"`
	EventType string          `json:"event_type"`
	Data      json.RawMessage `json:"data"`
}

// EntryRequestDTO is the incoming HTTP payload
type EntryRequestDTO struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

// CallbackDTO is the incoming webhook payload from the queue service
type CallbackDTO struct {
	RequestID string `json:"request_id"`
	Status    string `json:"status"`
}

// KafkaPayloadDTO is what we publish to Kafka inside EventEnvelope Data
type KafkaPayloadDTO struct {
	Username   string `json:"username"`
	Email      string `json:"email"`
	RequestID  string `json:"request_id"`
	WebhookURL string `json:"webhook_url"`
}

// EntryResult is the domain response
type EntryResult struct {
	Status    string `json:"status"`
	RequestID string `json:"request_id"`
}
