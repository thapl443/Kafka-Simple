package entry

import (
	"context"
	"log"
	"os"

	"github.com/google/uuid"
)

// MessagePublisher abstracts Kafka away
type MessagePublisher interface {
	PublishEntryRequest(ctx context.Context, tid string, payload KafkaPayloadDTO) error
}

type UseCase interface {
	ProcessEntry(ctx context.Context, dto EntryRequestDTO) (EntryResult, error)
	ProcessCallback(ctx context.Context, dto CallbackDTO) error
}

type useCase struct {
	publisher MessagePublisher
	repo      Repository
}

func NewUseCase(p MessagePublisher, r Repository) UseCase {
	return &useCase{
		publisher: p,
		repo:      r,
	}
}

func (u *useCase) ProcessEntry(ctx context.Context, dto EntryRequestDTO) (EntryResult, error) {
	requestID := uuid.New().String()
	tid := "TID-" + uuid.New().String()
	baseUrl := os.Getenv("ERP_BASE_URL")
	webhookURL := baseUrl + "/api/v1/users/callback/entry-floor"

	// 1. Save initial request to DB
	err := u.repo.SaveEntry(ctx, EntryResult{
		Status:    "Processing",
		RequestID: requestID,
	}, dto.Username, dto.Email)
	if err != nil {
		return EntryResult{}, err
	}

	payload := KafkaPayloadDTO{
		Username:   dto.Username,
		Email:      dto.Email,
		RequestID:  requestID,
		WebhookURL: webhookURL,
	}

	// 2. Publish to Kafka
	if err := u.publisher.PublishEntryRequest(ctx, tid, payload); err != nil {
		// Could update DB status to Failed here, but omitting for simplicity
		return EntryResult{}, err
	}

	log.Printf("[TID: %s] Produced message for Request ID: %s", tid, requestID)

	return EntryResult{
		Status:    "Processing",
		RequestID: requestID,
	}, nil
}

func (u *useCase) ProcessCallback(ctx context.Context, dto CallbackDTO) error {
	log.Printf("Updating DB for Request ID %s with Status: %s", dto.RequestID, dto.Status)
	return u.repo.UpdateEntryStatus(ctx, dto.RequestID, dto.Status)
}
