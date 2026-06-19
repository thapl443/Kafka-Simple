package repo

import (
	"context"
	"log-service/internal/model/entity"

	"gorm.io/gorm"
)

type repo struct {
	db *gorm.DB
}

type Repository interface {
	InsertLog(ctx context.Context, en entity.ImgLogEntity) (*uint, error)
}

func NewRepo(db *gorm.DB) Repository {
	return &repo{
		db: db,
	}
}

func (r *repo) InsertLog(ctx context.Context, en entity.ImgLogEntity) (*uint, error) {
	res := r.db.WithContext(ctx).Create(&en)
	if res.Error != nil {
		return nil, res.Error
	}
	return &en.ID, nil
}
