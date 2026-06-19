package registration

import (
	"time"

	"github.com/google/uuid"
)

// RegisterDTO represents transport data for registration
type RegisterDTO struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

// RegistrationResult represents domain model for registration response
type RegistrationResult struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}
