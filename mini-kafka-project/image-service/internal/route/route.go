package route

import (
	"image-service/internal/handler"
	"image-service/internal/model/dto"
	"image-service/internal/util"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
)

func Route(app *fiber.App, Handler handler.ImgHandler) {
	api := app.Group("api/v1/img")

	app.Get("/ready", func(c fiber.Ctx) error {
		util.DoLog("Heath Check Request", "INFO")
		now := time.Now()
		data := dto.HCRes{
			Message: "Hello World!",
		}

		res := dto.Res{
			Timestamp: now,
			Status:    "Success",
			Data:      data,
		}
		return c.Status(http.StatusOK).JSON(res)
	})

	app.Get("/healthz", func(c fiber.Ctx) error {
		util.DoLog("Heath Check Request", "INFO")
		now := time.Now()
		data := dto.HCRes{
			Message: "Hello World!",
		}

		res := dto.Res{
			Timestamp: now,
			Status:    "Success",
			Data:      data,
		}
		return c.Status(http.StatusOK).JSON(res)
	})

	app.Get("/test", func(c fiber.Ctx) error {
		util.DoLog("Heath Check Request", "INFO")
		now := time.Now()
		data := dto.HCRes{
			Message: "Hello World!",
		}

		res := dto.Res{
			Timestamp: now,
			Status:    "Success",
			Data:      data,
		}
		return c.Status(http.StatusOK).JSON(res)
	})

	api.Post("/presign", Handler.GetPresinged)
	api.Put("/uploaded", Handler.SaveImage)
	api.Get("/Get/:id", Handler.GetAllImg)
	api.Get("/meta/:id", Handler.GetInfo)
	api.Post("/preview", Handler.PreviewImg)
	api.Put("/failStorage", Handler.FailUpload)
	api.Put("/failRetry", Handler.RetryFail)
}
