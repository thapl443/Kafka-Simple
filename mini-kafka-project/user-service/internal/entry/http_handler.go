package entry

import (
	"github.com/gofiber/fiber/v2"
)

type HTTPHandler struct {
	useCase UseCase
}

func NewHTTPHandler(app *fiber.App, uc UseCase) {
	handler := &HTTPHandler{
		useCase: uc,
	}

	app.Post("/api/v1/entry-floor", handler.HandleEntry)
	app.Post("/api/v1/users/callback/entry-floor", handler.HandleCallback)
}

func (h *HTTPHandler) HandleEntry(c *fiber.Ctx) error {
	var dto EntryRequestDTO
	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	result, err := h.useCase.ProcessEntry(c.Context(), dto)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to enqueue request"})
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

func (h *HTTPHandler) HandleCallback(c *fiber.Ctx) error {
	var dto CallbackDTO
	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	_ = h.useCase.ProcessCallback(c.Context(), dto)
	return c.SendStatus(fiber.StatusOK)
}
