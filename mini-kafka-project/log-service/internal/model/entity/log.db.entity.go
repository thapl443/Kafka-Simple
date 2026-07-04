package entity

import (
	"time"

	"github.com/google/uuid"
)

type ImgLogEntity struct {
	ID          uint      `gorm:"primaryKey;column:idx"`
	Timestamp   time.Time `gorm:"column:timestamp"`
	RequestID   uuid.UUID `gorm:"column:request_id"`
	RequestUser uuid.UUID `gorm:"column:request_user"`
	ObjectKey   string    `gorm:"column:object_key"`
	Status      string    `gorm:"column:status"`
}

func (ImgLogEntity) TableName() string {
	return "image_log"
}
