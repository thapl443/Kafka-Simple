package entry

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	SaveEntry(ctx context.Context, entry EntryResult, username string, email string) error
	UpdateEntryStatus(ctx context.Context, requestID string, status string) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

// UserEntry mapped to the database schema
type UserEntry struct {
	RequestID string `gorm:"primaryKey;column:request_id"`
	Username  string `gorm:"column:username"`
	Email     string `gorm:"column:email"`
	Status    string `gorm:"column:status"`
}

func (r *repository) SaveEntry(ctx context.Context, entry EntryResult, username string, email string) error {
	dbEntry := UserEntry{
		RequestID: entry.RequestID,
		Username:  username,
		Email:     email,
		Status:    entry.Status,
	}
	return r.db.WithContext(ctx).Create(&dbEntry).Error
}

func (r *repository) UpdateEntryStatus(ctx context.Context, requestID string, status string) error {
	return r.db.WithContext(ctx).Model(&UserEntry{}).Where("request_id = ?", requestID).Update("status", status).Error
}
