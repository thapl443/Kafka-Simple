package service

import (
	"context"
	"fmt"
	"log-service/internal/model/dto"
	"log-service/internal/model/entity"
	"log-service/internal/repo"
)

type service struct {
	r repo.Repository
}

type Service interface {
	Logging(ctx context.Context, req dto.KafkaPayload, main dto.LogTopic) (*uint, error)
}

func NewService(r repo.Repository) Service {
	return &service{
		r: r,
	}
}

func (s *service) Logging(ctx context.Context, req dto.KafkaPayload, main dto.LogTopic) (*uint, error) {

	fmt.Println("in Logging")
	en := entity.ImgLogEntity{
		Timestamp:   req.Timestamp,
		RequestID:   req.RequestID,
		RequestUser: req.UserID,
		ObjectKey:   main.ObjectKey,
		Status:      main.Status,
	}

	return s.r.InsertLog(ctx, en)
}
