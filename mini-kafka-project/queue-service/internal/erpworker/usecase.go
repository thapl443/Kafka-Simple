package erpworker

import (
	"context"
)

type MessagePublisher interface {
	PublishResponse(ctx context.Context, tid string, res ResponseMessageDTO) error
}

type ERPClient interface {
	RegisterERP(ctx context.Context, dto ERPRegisterDTO) (bool, error)
}

type WebhookClient interface {
	SendWebhook(ctx context.Context, url string, dto WebhookDTO) error
}

type UseCase interface {
	ProcessERPRequest(ctx context.Context, tid string, req RequestMessageDTO) error
	ProcessERPResponse(ctx context.Context, tid string, res ResponseMessageDTO) error
}

type useCase struct {
	publisher     MessagePublisher
	erpClient     ERPClient
	webhookClient WebhookClient
}

func NewUseCase(p MessagePublisher, ec ERPClient, wc WebhookClient) UseCase {
	return &useCase{
		publisher:     p,
		erpClient:     ec,
		webhookClient: wc,
	}
}

func (u *useCase) ProcessERPRequest(ctx context.Context, tid string, req RequestMessageDTO) error {
	erpDto := ERPRegisterDTO{
		Username: req.Username,
		Email:    req.Email,
	}

	success, _ := u.erpClient.RegisterERP(ctx, erpDto)

	status := "FAILED"
	if success {
		status = "SUCCESS"
	}

	res := ResponseMessageDTO{
		RequestID:  req.RequestID,
		Status:     status,
		WebhookURL: req.WebhookURL,
	}

	return u.publisher.PublishResponse(ctx, tid, res)
}

func (u *useCase) ProcessERPResponse(ctx context.Context, tid string, res ResponseMessageDTO) error {
	wbDto := WebhookDTO{
		RequestID: res.RequestID,
		Status:    res.Status,
	}

	return u.webhookClient.SendWebhook(ctx, res.WebhookURL, wbDto)
}
