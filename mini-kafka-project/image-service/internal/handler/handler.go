package handler

import (
	"image-service/internal/model/dto"
	"image-service/internal/service"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service service.ImgService
}

type ImgHandler interface {
	GetPresinged(c fiber.Ctx) error
	FailUpload(c fiber.Ctx) error
	SaveImage(c fiber.Ctx) error
	GetAllImg(c fiber.Ctx) error
	GetInfo(c fiber.Ctx) error
	PreviewImg(c fiber.Ctx) error
	RetryFail(c fiber.Ctx) error
}

func Init(service service.ImgService) ImgHandler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetPresinged(c fiber.Ctx) error {

	var req dto.PresignRequest

	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	url, objectKey, err := h.service.GeneratePresigned(c.Context(), req)
	if err != nil {
		return c.Status(500).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	res := dto.Res{
		Timestamp: time.Now(),
		Status:    "Success",
		Data: dto.PresignedRes{
			Url:       *url,
			ObjectKey: *objectKey,
		},
	}

	return c.Status(http.StatusOK).JSON(res)
}

func (h *Handler) SaveImage(c fiber.Ctx) error {
	var req dto.UpdateImage
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	//Check field
	if req.ObjcetKey == nil {
		return c.Status(http.StatusBadRequest).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: "Object key not found!",
			},
		})
	}

	if req.UserID == nil {
		return c.Status(http.StatusBadRequest).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: "UseId not found!",
			},
		})
	}

	//throw to service
	if err := h.service.CheckFile(c.Context(), req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	res := dto.Res{
		Timestamp: time.Now(),
		Status:    "Success",
		Data: dto.HCRes{
			Message: "Request recieved",
		},
	}

	return c.Status(http.StatusAccepted).JSON(res)
}

func (h *Handler) GetAllImg(c fiber.Ctx) error {
	id := c.Params("id")

	URLs, err := h.service.GetAllImg(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	return c.Status(http.StatusOK).JSON(dto.Res{
		Timestamp: time.Now(),
		Status:    "Success",
		Data: map[string][]string{
			"URLs": URLs,
		},
	})
}

func (h *Handler) GetInfo(c fiber.Ctx) error {
	id := c.Params("id")

	//throw to service
	res, err := h.service.ReceiveImgInfo(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	return c.Status(http.StatusOK).JSON(dto.Res{
		Timestamp: time.Now(),
		Status:    "Success",
		Data:      res,
	})
}

func (h *Handler) PreviewImg(c fiber.Ctx) error {
	var req dto.PreviewRequest

	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	url, err := h.service.GetImgById(c.Context(), req.ObjectId, req.ObjectName, req.UserID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	return c.Status(http.StatusOK).JSON(dto.Res{
		Timestamp: time.Now(),
		Status:    "Success",
		Data: dto.PresignedRes{
			Url: url,
		},
	})
}

func (h *Handler) FailUpload(c fiber.Ctx) error {
	var req dto.UpdateImage

	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(400).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	//Check field
	if req.ObjcetKey == nil {
		return c.Status(http.StatusBadRequest).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: "Object key not found!",
			},
		})
	}

	if req.UserID == nil {
		return c.Status(http.StatusBadRequest).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: "UseId not found!",
			},
		})
	}

	//throw to service Fail
	if err := h.service.FailUploadToS3(c.Context(), req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: "UseId not found!",
			},
		})
	}

	//throw to service getInfo
	res, err := h.service.ReceiveImgInfo(c.Context(), req.UserID.String())
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	return c.Status(http.StatusOK).JSON(dto.Res{
		Timestamp: time.Now(),
		Status:    "Success",
		Data:      res,
	})
}

func (h *Handler) RetryFail(c fiber.Ctx) error {
	var req dto.PreviewRequest

	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	//throw to service
	resData, err := h.service.RetryFail(c.Context(), req.ObjectId, req.ObjectName, req.UserID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(dto.Res{
			Timestamp: time.Now(),
			Status:    "Error",
			Data: dto.HCRes{
				Message: err.Error(),
			},
		})
	}

	res := dto.Res{
		Timestamp: time.Now(),
		Status:    "Success",
		Data:      resData,
	}

	return c.Status(http.StatusAccepted).JSON(res)
}
