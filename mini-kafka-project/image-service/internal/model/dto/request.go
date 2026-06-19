package dto

import "github.com/google/uuid"

type PresignRequest struct {
	UserID      uuid.UUID `json:"userId"`
	FileName    string    `json:"fileName"`
	ContentType string    `json:"contentType"`
}

type UpdateImage struct {
	UserID    *uuid.UUID `json:"userId"`
	ObjcetKey *string    `json:"objectKey"`
}

type PreviewRequest struct {
	UserID     string `json:"userId"`
	ObjectId   string `json:"objectId"`
	ObjectName string `json:"objectName"`
}
