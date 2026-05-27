package main

import (
	"fmt"
	"log"

	"contentsy/config"
	"contentsy/database"
	"contentsy/handlers"
	"contentsy/middleware"
	"contentsy/repositories"
	"contentsy/routes"
	"contentsy/usecases"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	fiberlog "github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	middleware.SetJWTSecret(cfg.JWTSecret)

	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Repositories
	userRepo := repositories.NewUserRepository(database.DB)
	postRepo := repositories.NewPostRepository(database.DB)
	pubRepo := repositories.NewPublicationRepository(database.DB)
	platformRepo := repositories.NewPlatformRepository(database.DB)
	accountRepo := repositories.NewPlatformAccountRepository(database.DB)

	// Use cases
	authUC := usecases.NewAuthUseCase(userRepo, cfg.JWTSecret)
	postUC := usecases.NewPostUseCase(postRepo)
	pubUC := usecases.NewPublicationUseCase(pubRepo, postRepo, platformRepo, accountRepo)
	platformUC := usecases.NewPlatformUseCase(platformRepo, accountRepo)

	// Handlers
	h := &routes.Handlers{
		Auth:        handlers.NewAuthHandler(authUC),
		Post:        handlers.NewPostHandler(postUC),
		Publication: handlers.NewPublicationHandler(pubUC),
		Platform:    handlers.NewPlatformHandler(platformUC),
	}

	app := fiber.New(fiber.Config{
		BodyLimit: 20 * 1024 * 1024,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return c.Status(code).JSON(fiber.Map{"error": "Internal server error"})
		},
	})

	app.Use(fiberlog.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	routes.SetupRoutes(app, h)

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	port := cfg.Port
	log.Printf("Contentsy backend starting on port %s", port)
	if err := app.Listen(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}