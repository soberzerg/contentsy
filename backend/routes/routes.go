package routes

import (
	"contentsy/handlers"
	"contentsy/middleware"

	"github.com/gofiber/fiber/v2"
)

type Handlers struct {
	Auth         *handlers.AuthHandler
	Post         *handlers.PostHandler
	Publication  *handlers.PublicationHandler
	Platform    *handlers.PlatformHandler
}

func SetupRoutes(app *fiber.App, h *Handlers) {
	api := app.Group("/api/v1")

	// Public routes
	auth := api.Group("/auth")
	auth.Get("/setup-status", h.Auth.SetupStatus)
	auth.Post("/register", h.Auth.Register)
	auth.Post("/login", h.Auth.Login)

	// Protected routes
	protected := api.Group("", middleware.AuthRequired())

	// Posts
	posts := protected.Group("/posts")
	posts.Get("/", h.Post.List)
	posts.Post("/", h.Post.Create)
	posts.Get("/:id", h.Post.Get)
	posts.Put("/:id", h.Post.Update)
	posts.Delete("/:id", h.Post.Delete)

	// Publications
	publications := protected.Group("/publications")
	publications.Get("/", h.Publication.List)
	publications.Post("/schedule", h.Publication.Schedule)
	publications.Post("/publish-now", h.Publication.PublishNow)
	publications.Get("/calendar", h.Publication.GetCalendar)

	// Platforms
	platforms := protected.Group("/platforms")
	platforms.Get("/", h.Platform.ListPlatforms)
	platforms.Post("/", h.Platform.CreatePlatform)

	// Platform accounts
	accounts := protected.Group("/accounts")
	accounts.Get("/", h.Platform.ListAccounts)
	accounts.Post("/", h.Platform.CreateAccount)
	accounts.Put("/:id", h.Platform.UpdateAccount)
	accounts.Delete("/:id", h.Platform.DeleteAccount)
}