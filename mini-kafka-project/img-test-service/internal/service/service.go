package service

import (
	"context"
	"errors"
	"img-test-service/internal/esp/producer"
	"img-test-service/internal/model/dto"
	"img-test-service/internal/storage"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type service struct {
	storage       *storage.Storage
	logPublisher  producer.MessagePublisher
	testPublisher producer.MessagePublisher
}

type Service interface {
	ConsumerService(ctx context.Context, req dto.KafkaPayloadReq) error
}

func NewService(storage *storage.Storage, logPublisher producer.MessagePublisher, testPublisher producer.MessagePublisher) Service {
	return &service{
		storage:       storage,
		logPublisher:  logPublisher,
		testPublisher: testPublisher,
	}
}

func (s *service) ConsumerService(ctx context.Context, req dto.KafkaPayloadReq) error {

	Status := "Success"
	// check availabilirt
	if err := s.imageTestAailability(ctx, req); err != nil {
		Status = "Fail"
	}

	//pubTolog
	logMess := dto.KafkaPayload{
		RequestID: req.RequestID,
		Timestamp: req.Timestamp,
		UserID:    req.UserID,
		Data: dto.LogTopic{
			ObjectKey: req.Data.ObjectKey,
			Status:    Status,
		},
	}
	tid := "TID-" + uuid.New().String()
	if err := s.logPublisher.PublishMessage(ctx, "Log_REQUEST_CREATE", tid, logMess); err != nil {
		return err
	}

	//pubToRes
	testMess := dto.KafkaPayload{
		RequestID: req.RequestID,
		Timestamp: req.Timestamp,
		UserID:    req.UserID,
		Data: dto.TestTopic{
			ObjectKey: req.Data.ObjectKey,
			Flag:      Status,
		},
	}
	if err := s.testPublisher.PublishMessage(ctx, "Test_RESPONSE_CREATE", tid, testMess); err != nil {
		return err
	}

	return nil
}

func (s *service) imageTestAailability(ctx context.Context, req dto.KafkaPayloadReq) error {
	retry, err := strconv.Atoi(os.Getenv("RETRY_TEST"))
	if err != nil {
		return err
	}

	waitTime, err := strconv.Atoi(os.Getenv("WAIT_TIME_SEC"))

	for i := 0; i < retry; i++ {

		log.Printf("Test request: [%s] round [%d] {Start}", req.RequestID, i+1)
		status, err := s.storage.CheckAvailable(ctx, req.Data.ObjectKey)

		if err != nil {
			return err
		}

		if status == true {
			log.Printf("Test request: [%s] round [%d] {Success}", req.RequestID, i+1)
			return nil
		}

		log.Printf("Test request: [%s] round [%d] {Fail}", req.RequestID, i+1)
		time.Sleep(time.Duration(waitTime) * time.Second)
	}

	log.Printf("Test request: [%s] {Not Found}", req.RequestID)
	return errors.New("Image not available")
}
