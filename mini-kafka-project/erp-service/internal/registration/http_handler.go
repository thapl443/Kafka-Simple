package registration

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)

type HTTPHandler struct {
	useCase UseCase
}

func NewHTTPHandler(app *fiber.App, uc UseCase) {
	handler := &HTTPHandler{
		useCase: uc,
	}

	app.Post("/api/v1/erp/register", handler.Register)
}

func (h *HTTPHandler) Register(c *fiber.Ctx) error {
	var dto RegisterDTO

	fmt.Println("Found Request")

	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	result, err := h.useCase.Register(c.Context(), dto)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(result)
}
