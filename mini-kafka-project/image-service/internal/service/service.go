package service

import (
	"context"
	"fmt"
	"image-service/internal/esp/producer"
	"image-service/internal/model/dto"
	"image-service/internal/repo"
	"image-service/internal/storage"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
)

type Service struct {
	Storage *storage.Storage
	LogPub  producer.MessagePublisher
	TestPub producer.MessagePublisher
	Repo    repo.Repository
}

type ImgService interface {
	GeneratePresigned(ctx context.Context, req dto.PresignRequest) (*string, *string, error)
	CheckFile(ctx context.Context, req dto.UpdateImage) error
	UpdateTestStatus(ctx context.Context, req dto.KafkaPayload, main dto.TestTopic) error
	GetAllImg(ctx context.Context, id string) ([]string, error)
	ReceiveImgInfo(ctx context.Context, id string) ([]dto.ImgInfoRes, error)
	GetImgById(ctx context.Context, objectId string, objectName string, userid string) (string, error)
	FailUploadToS3(ctx context.Context, req dto.UpdateImage) error
	RetryFail(ctx context.Context, objectId string, objectName string, userid string) (*dto.ImgInfoRes, error)
}

// inti service
func ServiceInit(storage *storage.Storage, logProdcer producer.MessagePublisher, testProducer producer.MessagePublisher, repo repo.Repository) ImgService {
	return &Service{
		Storage: storage,
		LogPub:  logProdcer,
		TestPub: testProducer,
		Repo:    repo,
	}
}

// Gen presign main function
func (s *Service) GeneratePresigned(ctx context.Context, req dto.PresignRequest) (*string, *string, error) {

	//Create objectkey
	objectKey := fmt.Sprintf(
		"images/%s/%s_%s",
		req.UserID,
		uuid.NewString(),
		req.FileName,
	)

	//get persignurl
	url, err := s.Storage.PresignUpload(
		ctx,
		objectKey,
		req.ContentType,
	)

	if err != nil {
		return nil, nil, err
	}

	//log status Init
	if err := s.sendLog(ctx, req.UserID, "INIT", objectKey); err != nil {
		return nil, nil, err
	}

	//create img uploaded
	if err := s.Repo.CreateUpload(ctx, objectKey, "INIT", req.UserID.String()); err != nil {
		return nil, nil, err
	}

	// return url, objKey, err flag
	return &url, &objectKey, nil
}

// publog
func (s *Service) sendLog(ctx context.Context, UID uuid.UUID, status string, objectKey string) error {
	tid := "TID-" + uuid.New().String()

	payload := dto.KafkaPayload{
		RequestID: uuid.New().String(),
		Timestamp: time.Now(),
		UserID:    UID,
		Data: dto.LogTopic{
			ObjectKey: objectKey,
			Status:    status,
		},
	}

	return s.LogPub.PublishMessage(ctx, "LOG_REQUEST_CREATE", tid, payload)
}

func (s *Service) CheckFile(ctx context.Context, req dto.UpdateImage) error {

	//check user id and object id if not found return error not found
	if err := s.Repo.CheckOwner(ctx, req.UserID.String(), *req.ObjcetKey); err != nil {
		return err
	}

	// send log
	if err := s.sendLog(ctx, *req.UserID, "On Process", *req.ObjcetKey); err != nil {
		return err
	}

	// send to test
	if err := s.sendTest(ctx, *req.UserID, *req.ObjcetKey); err != nil {
		return err
	}
	// set on testing status on db
	feature := map[string]any{
		"update_date": time.Now(),
		"status":      "Processing",
	}

	if err := s.Repo.UpdateStatus(ctx, *req.ObjcetKey, feature); err != nil {
		return err
	}

	return nil
}

// pubtest
func (s *Service) sendTest(ctx context.Context, UID uuid.UUID, objectKey string) error {
	tid := "TID-" + uuid.New().String()

	payload := dto.KafkaPayload{
		RequestID: uuid.New().String(),
		Timestamp: time.Now(),
		UserID:    UID,
		Data: dto.TestTopic{
			ObjectKey: objectKey,
			Flag:      "Testing",
		},
	}

	return s.TestPub.PublishMessage(ctx, "Test_REQUEST_CREATE", tid, payload)
}

func (s *Service) UpdateTestStatus(ctx context.Context, req dto.KafkaPayload, main dto.TestTopic) error {
	feature := map[string]any{
		"update_date": time.Now(),
		"status":      main.Flag,
	}

	//check user id and object id if not found return error not found
	if err := s.Repo.CheckOwner(ctx, req.UserID.String(), main.ObjectKey); err != nil {
		return err
	}

	if err := s.Repo.UpdateStatus(ctx, main.ObjectKey, feature); err != nil {
		return err
	}

	return nil
}

func (s *Service) GetAllImg(ctx context.Context, id string) ([]string, error) {
	//get object key
	en, err := s.Repo.GetAllImgOfUSER(ctx, id)
	if err != nil {
		return nil, err
	}
	// send key to get url
	URLs := make([]string, 0, len(en))
	for _, e := range en {
		url, err := s.imgURL(ctx, e.ObjectKey)
		if err != nil {
			return nil, err
		}

		URLs = append(URLs, url)
	}

	// return url
	return URLs, nil
}

func (s *Service) imgURL(ctx context.Context, objectKey string) (string, error) {

	req, err := s.Storage.Presign.PresignGetObject(
		ctx,
		&s3.GetObjectInput{
			Bucket: aws.String(s.Storage.Bucket),
			Key:    aws.String(objectKey),
		},
		s3.WithPresignExpires(15*time.Minute),
	)

	if err != nil {
		return "", err
	}

	return req.URL, nil

}

func (s *Service) ReceiveImgInfo(ctx context.Context, id string) ([]dto.ImgInfoRes, error) {
	_, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	//throw to repo
	en, err := s.Repo.GetImgInfo(ctx, id)
	if err != nil {
		return nil, err
	}

	res := make([]dto.ImgInfoRes, 0, len(en))

	for _, e := range en {
		//extract object key
		extract1 := strings.Split(e.ObjectKey, "/")
		extract2 := strings.Split(extract1[len(extract1)-1], "_")

		// merge filename
		var mergeName string
		for i := 1; i < len(extract2); i++ {
			mergeName += extract2[i]
		}

		var temp dto.ImgInfoRes

		//map data
		temp.Name = mergeName
		temp.Id = extract2[0]
		temp.Status = e.Status
		temp.UpdateDate = e.UpdateDate
		temp.UploadDate = e.UploadDate

		res = append(res, temp)
	}

	return res, nil
}

func (s *Service) GetImgById(ctx context.Context, objectId string, objectName string, userid string) (string, error) {
	objectKey := "images/" + userid + "/" + objectId + "_" + objectName

	if err := s.Repo.CheckOwner(ctx, userid, objectKey); err != nil {
		return "", err
	}

	return s.imgURL(ctx, objectKey)
}

func (s *Service) FailUploadToS3(ctx context.Context, req dto.UpdateImage) error {
	//check user id and object id if not found return error not found
	if err := s.Repo.CheckOwner(ctx, req.UserID.String(), *req.ObjcetKey); err != nil {
		return err
	}

	// send log
	if err := s.sendLog(ctx, *req.UserID, "Fail", *req.ObjcetKey); err != nil {
		return err
	}

	//Update DB
	feature := map[string]any{
		"update_date": time.Now(),
		"status":      "Fail",
	}

	if err := s.Repo.UpdateStatus(ctx, *req.ObjcetKey, feature); err != nil {
		return err
	}

	return nil
}

func (s *Service) RetryFail(ctx context.Context, objectId string, objectName string, userid string) (*dto.ImgInfoRes, error) {
	objectKey := "images/" + userid + "/" + objectId + "_" + objectName
	uid, err := uuid.Parse(userid)
	if err != nil {
		return nil, err
	}
	newReq := dto.UpdateImage{
		UserID:    &uid,
		ObjcetKey: &objectKey,
	}

	if err := s.CheckFile(ctx, newReq); err != nil {
		return nil, err
	}

	en, err := s.Repo.GetInfoById(ctx, objectKey)
	if err != nil {
		return nil, err
	}

	var res dto.ImgInfoRes

	res.UpdateDate = en.UpdateDate
	res.Status = en.Status

	return &res, nil
}
