package dto

import (
	"time"
)

type Res struct {
	Timestamp time.Time `json:"timestamp"`
	Status    string    `json:"status"`
	Data      any       `json:"data"`
}

type HCRes struct {
	Message string `json:"message"`
}

type PresignedRes struct {
	Url       string `json:"url"`
	ObjectKey string `json:"objectKey"`
}

type URLsRes struct {
	URLs []string `json:"urls"`
}

type ImgInfoRes struct {
	Id         string    `json:"id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	UploadDate time.Time `json:"createdAt"`
	UpdateDate time.Time `json:"lastUpdate"`
}
