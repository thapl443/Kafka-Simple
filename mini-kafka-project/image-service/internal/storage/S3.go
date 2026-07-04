package storage

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type Storage struct {
	Bucket  string
	Presign *s3.PresignClient
}

func NewStorage(
	bucket string,
	client *s3.Client,
) *Storage {
	return &Storage{
		Bucket:  bucket,
		Presign: s3.NewPresignClient(client),
	}
}

func (s *Storage) PresignUpload(
	ctx context.Context,
	key string,
	contentType string,
) (string, error) {

	req, err := s.Presign.PresignPutObject(
		ctx,
		&s3.PutObjectInput{
			Bucket:      aws.String(s.Bucket),
			Key:         aws.String(key),
			ContentType: aws.String(contentType),
		},
	)
	if err != nil {
		return "", err
	}

	return req.URL, nil
}
