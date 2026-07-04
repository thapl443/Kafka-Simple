package erpworker

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type erpClient struct {
	client  *http.Client
	baseURL string
}

func NewERPClient(baseURL string) ERPClient {
	return &erpClient{
		client:  &http.Client{Timeout: 10 * time.Second},
		baseURL: baseURL,
	}
}

func (c *erpClient) RegisterERP(ctx context.Context, dto ERPRegisterDTO) (bool, error) {
	reqBytes, _ := json.Marshal(dto)

	req, _ := http.NewRequestWithContext(ctx, "POST", c.baseURL+"/api/v1/erp/register", bytes.NewBuffer(reqBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("ERP Client: Request failed: %v", err)
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return true, nil
	}
	
	log.Printf("ERP Client: Received non-200 status: %d", resp.StatusCode)
	return false, nil
}
