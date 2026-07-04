package erpworker

import "encoding/json"

// EventEnvelope is the wrapper for all Kafka messages
type EventEnvelope struct {
	TID       string          `json:"tid"`
	EventType string          `json:"event_type"`
	Data      json.RawMessage `json:"data"`
}

// RequestMessageDTO is the incoming payload from erp-request-topic
type RequestMessageDTO struct {
	Username   string `json:"username"`
	Email      string `json:"email"`
	RequestID  string `json:"request_id"`
	WebhookURL string `json:"webhook_url"`
}

// ERPRegisterDTO is what we send to the erp-service
type ERPRegisterDTO struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

// ResponseMessageDTO is what we produce to erp-response-topic
type ResponseMessageDTO struct {
	RequestID  string `json:"request_id"`
	Status     string `json:"status"`
	WebhookURL string `json:"webhook_url"`
}

// WebhookDTO is what we send to the webhook
type WebhookDTO struct {
	RequestID string `json:"request_id"`
	Status    string `json:"status"`
}
