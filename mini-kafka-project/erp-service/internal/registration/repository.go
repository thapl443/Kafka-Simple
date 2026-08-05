package registration

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	SaveRegistration(ctx context.Context, registration RegistrationResult) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

// ErpRegistration mapped to the database schema
type ErpRegistration struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;column:id"`
	Username  string    `gorm:"column:username"`
	Email     string    `gorm:"column:email"`
	Status    string    `gorm:"column:status"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (r *repository) SaveRegistration(ctx context.Context, reg RegistrationResult) error {
	dbReg := ErpRegistration{
		ID:        uuid.New(),
		Username:  reg.Username,
		Email:     reg.Email,
		Status:    reg.Status,
		CreatedAt: reg.CreatedAt,
	}

	return r.db.WithContext(ctx).Create(&dbReg).Error
}
