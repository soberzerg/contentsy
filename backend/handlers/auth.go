package handlers

import (
	"contentsy/usecases"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	uc *usecases.AuthUseCase
}

func NewAuthHandler(uc *usecases.AuthUseCase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

func (h *AuthHandler) SetupStatus(c *fiber.Ctx) error {
	needsSetup, err := h.uc.SetupStatus()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to check setup status"})
	}
	return c.JSON(fiber.Map{"needs_setup": needsSetup})
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var input usecases.RegisterInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.uc.Register(input)
	if err != nil {
		switch err {
		case usecases.ErrInvalidInput:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		case usecases.ErrConflict:
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "A user with this email already exists"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Registration failed"})
		}
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var input usecases.LoginInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.uc.Login(input)
	if err != nil {
		switch err {
		case usecases.ErrInvalidInput:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		case usecases.ErrUnauthorized:
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid email or password"})
		case usecases.ErrAccessExpired:
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Your access has expired"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Login failed"})
		}
	}

	return c.JSON(resp)
}