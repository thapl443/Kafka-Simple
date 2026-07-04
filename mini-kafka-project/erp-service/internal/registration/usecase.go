package registration

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type UseCase interface {
	Register(ctx context.Context, dto RegisterDTO) (RegistrationResult, error)
}

type useCase struct {
	repo Repository
}

func NewUseCase(r Repository) UseCase {
	return &useCase{repo: r}
}

func (u *useCase) Register(ctx context.Context, dto RegisterDTO) (RegistrationResult, error) {
	// Simulating processing delay 1s
	time.Sleep(1 * time.Second)

	// Business Rule: trigger-500
	if dto.Username == "trigger-500" {
		return RegistrationResult{}, errors.New("internal server error triggered by business rule")
	}

	result := RegistrationResult{
		ID:        uuid.New(),
		Username:  dto.Username,
		Email:     dto.Email,
		Status:    "SUCCESS",
		CreatedAt: time.Now(),
	}

	// Save to DB
	if err := u.repo.SaveRegistration(ctx, result); err != nil {
		return RegistrationResult{}, err
	}

	return result, nil
}
