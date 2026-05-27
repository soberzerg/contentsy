package handlers

import (
	"strconv"

	"contentsy/usecases"

	"github.com/gofiber/fiber/v2"
)

type PlatformHandler struct {
	uc *usecases.PlatformUseCase
}

func NewPlatformHandler(uc *usecases.PlatformUseCase) *PlatformHandler {
	return &PlatformHandler{uc: uc}
}

func (h *PlatformHandler) ListPlatforms(c *fiber.Ctx) error {
	platforms, err := h.uc.ListPlatforms()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to list platforms"})
	}

	return c.JSON(platforms)
}

func (h *PlatformHandler) CreatePlatform(c *fiber.Ctx) error {
	var input usecases.CreatePlatformInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	platform, err := h.uc.CreatePlatform(input)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create platform"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"platform": platform})
}

func (h *PlatformHandler) ListAccounts(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	accounts, err := h.uc.ListAccounts(userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to list accounts"})
	}

	return c.JSON(fiber.Map{"accounts": accounts})
}

func (h *PlatformHandler) CreateAccount(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	var input usecases.CreatePlatformAccountInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	input.OwnerID = userID

	account, err := h.uc.CreateAccount(input)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"account": account})
}

func (h *PlatformHandler) UpdateAccount(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	var input usecases.CreatePlatformAccountInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	input.OwnerID = userID

	account, err := h.uc.UpdateAccount(uint(id), userID, input)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(fiber.Map{"account": account})
}

func (h *PlatformHandler) DeleteAccount(c *fiber.Ctx) error {
	userID := c.Locals("userID").(uint)
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	if err := h.uc.DeleteAccount(uint(id), userID); err != nil {
		return handleError(c, err)
	}

	return c.JSON(fiber.Map{"message": "Account deleted"})
}