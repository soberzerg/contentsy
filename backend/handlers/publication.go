package handlers

import (
	"strconv"

	"contentsy/repositories"
	"contentsy/usecases"

	"github.com/gofiber/fiber/v2"
)

type PublicationHandler struct {
	uc *usecases.PublicationUseCase
}

func NewPublicationHandler(uc *usecases.PublicationUseCase) *PublicationHandler {
	return &PublicationHandler{uc: uc}
}

func (h *PublicationHandler) Schedule(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var input usecases.SchedulePublicationInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	input.OwnerID = userID

	pub, err := h.uc.SchedulePublication(input)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"publication": pub})
}

func (h *PublicationHandler) PublishNow(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var input usecases.PublishNowInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	input.OwnerID = userID

	pub, err := h.uc.PublishNow(input)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(fiber.Map{"publication": pub})
}

func (h *PublicationHandler) GetCalendar(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	if startDate == "" || endDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "start_date and end_date are required"})
	}

	publications, err := h.uc.GetCalendar(userID, startDate, endDate)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(fiber.Map{"publications": publications})
}

func (h *PublicationHandler) List(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	filter := repositories.PublicationFilter{
		OwnerID:    userID,
		PostID:     uintFromQuery(c, "post_id"),
		PlatformID: uintFromQuery(c, "platform_id"),
		Status:     c.Query("status"),
		Limit:      limit,
		Offset:     offset,
	}

	publications, total, err := h.uc.List(filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to list publications"})
	}

	return c.JSON(fiber.Map{
		"publications": publications,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

func uintFromQuery(c *fiber.Ctx, key string) uint {
	if v := c.Query(key); v != "" {
		if id, err := strconv.ParseUint(v, 10, 64); err == nil {
			return uint(id)
		}
	}
	return 0
}