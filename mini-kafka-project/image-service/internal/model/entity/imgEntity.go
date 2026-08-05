package entity

import (
	"time"

	"github.com/google/uuid"
)

type ImgEntity struct {
	ObjectKey  string    `gorm:"primaryKey;column:object_key"`
	Status     string    `gorm:"column:status"`
	UploadDate time.Time `gorm:"column:upload_date"`
	UploadBy   uuid.UUID `gorm:"column:upload_by"`
	UpdateDate time.Time `gorm:"column:update_date"`
}

func (ImgEntity) TableName() string {
	return "image"
}
