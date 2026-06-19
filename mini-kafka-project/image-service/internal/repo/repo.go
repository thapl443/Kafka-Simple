package repo

import (
	"context"
	"errors"
	"image-service/internal/model/entity"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	CreateUpload(ctx context.Context, objectKey string, status string, userID string) error
	CheckOwner(ctx context.Context, userId string, objectKey string) error
	UpdateStatus(ctx context.Context, objectKey string, feature map[string]any) error
	GetAllImgOfUSER(ctx context.Context, id string) ([]entity.ImgEntity, error)
	GetImgInfo(ctx context.Context, id string) ([]entity.ImgEntity, error)
	GetInfoById(ctx context.Context, id string) (*entity.ImgEntity, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) CreateUpload(ctx context.Context, objectKey string, status string, userID string) error {

	UID, err := uuid.Parse(userID)
	if err != nil {
		return err
	}
	en := entity.ImgEntity{
		ObjectKey:  objectKey,
		Status:     status,
		UploadDate: time.Now(),
		UploadBy:   UID,
		UpdateDate: time.Now(),
	}
	return r.db.WithContext(ctx).Create(en).Error
}

func (r *repository) CheckOwner(ctx context.Context, userId string, objectKey string) error {
	var res entity.ImgEntity

	err := r.db.WithContext(ctx).Where("object_key = ? AND upload_by = ?", objectKey, userId).First(&res).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errors.New("File or owner not match.")
	} else if err != nil {
		return err
	} else {
		return nil
	}
}

func (r *repository) UpdateStatus(ctx context.Context, objectKey string, feature map[string]any) error {
	err := r.db.Model(&entity.ImgEntity{}).WithContext(ctx).Where("object_key = ?", objectKey).Updates(feature).Error
	if err != nil {
		return err
	}
	return nil
}

func (r *repository) GetAllImgOfUSER(ctx context.Context, id string) ([]entity.ImgEntity, error) {
	var en []entity.ImgEntity

	if err := r.db.Select("object_key").Where("upload_by = ? AND status = ?", id, "Success").Order("upload_date").Find(&en).Error; err != nil {
		return nil, err
	}

	return en, nil

}

func (r *repository) GetImgInfo(ctx context.Context, id string) ([]entity.ImgEntity, error) {
	var en []entity.ImgEntity

	if err := r.db.Select("object_key, status, upload_date, update_date").Where("upload_by = ?", id).Order("upload_date").Find(&en).Error; err != nil {
		return nil, err
	}

	return en, nil
}

func (r *repository) GetInfoById(ctx context.Context, id string) (*entity.ImgEntity, error) {
	var en entity.ImgEntity

	if err := r.db.Select("object_key, status, upload_date, update_date").Where("object_key = ?", id).First(&en).Error; err != nil {
		return nil, err
	}

	return &en, nil
}
