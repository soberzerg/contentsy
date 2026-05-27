package handlers

import (
	"strconv"

	"contentsy/repositories"
	"contentsy/usecases"

	"github.com/gofiber/fiber/v2"
)

type PostHandler struct {
	uc *usecases.PostUseCase
}

func NewPostHandler(uc *usecases.PostUseCase) *PostHandler {
	return &PostHandler{uc: uc}
}

func (h *PostHandler) List(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	limit, _ := strconv.Atoi(c.Query("limit", "50"))
	offset, _ := strconv.Atoi(c.Query("offset", "0"))

	filter := repositories.PostFilter{
		OwnerID:   userID,
		Search:    c.Query("search"),
		Status:    c.Query("status"),
		Type:      c.Query("type"),
		SortBy:    c.Query("sort_by"),
		SortOrder: c.Query("sort_order"),
		Limit:     limit,
		Offset:    offset,
	}

	posts, total, err := h.uc.List(filter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to list posts"})
	}

	return c.JSON(fiber.Map{
		"posts":  posts,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *PostHandler) Get(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	id, err := parseID(c, "id")
	if err != nil {
		return nil
	}

	post, err := h.uc.GetByID(id, userID)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(post)
}

func (h *PostHandler) Create(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var input usecases.CreatePostInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	input.OwnerID = userID

	post, err := h.uc.Create(input)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"post": post})
}

func (h *PostHandler) Update(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	id, err := parseID(c, "id")
	if err != nil {
		return nil
	}

	var input usecases.UpdatePostInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	post, err := h.uc.Update(id, userID, input)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(fiber.Map{"post": post})
}

func (h *PostHandler) Delete(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	id, err := parseID(c, "id")
	if err != nil {
		return nil
	}

	if err := h.uc.Delete(id, userID); err != nil {
		return handleError(c, err)
	}

	return c.JSON(fiber.Map{"message": "Post deleted"})
}

func parseID(c *fiber.Ctx, param string) (uint, error) {
	id, err := strconv.ParseUint(c.Params(param), 10, 64)
	if err != nil {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
		return 0, err
	}
	return uint(id), nil
}

func handleError(c *fiber.Ctx, err error) error {
	switch err {
	case usecases.ErrNotFound:
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Not found"})
	case usecases.ErrUnauthorized:
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Access denied"})
	case usecases.ErrInvalidInput:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal server error"})
	}
}