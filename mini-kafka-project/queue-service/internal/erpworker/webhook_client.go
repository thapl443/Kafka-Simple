package erpworker

import (
	"bytes"
	"context"
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"time"
)

type webhookClient struct {
	client *http.Client
}

func NewWebhookClient() WebhookClient {
	return &webhookClient{
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *webhookClient) SendWebhook(ctx context.Context, url string, dto WebhookDTO) error {
	wbBytes, _ := json.Marshal(dto)

	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(wbBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("Webhook Client: Failed to send webhook to %s: %v", url, err)
		return err
	}
	defer resp.Body.Close()

	// Read response body purely to close it properly and prevent leaks
	_, _ = ioutil.ReadAll(resp.Body)

	log.Printf("Webhook Client: Successfully delivered webhook for Request ID %s to %s with HTTP Status %d", dto.RequestID, url, resp.StatusCode)
	return nil
}
