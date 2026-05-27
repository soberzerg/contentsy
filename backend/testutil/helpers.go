package testutil

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"contentsy/database"
	"contentsy/handlers"
	"contentsy/middleware"
	"contentsy/repositories"
	"contentsy/routes"
	"contentsy/usecases"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

const JWTSecret = "test-jwt-secret"

// RegisterUser registers a user and returns the auth token.
func RegisterUser(t *testing.T, app *fiber.App, email, password, name string) string {
	t.Helper()
	body := `{"email":"` + email + `","password":"` + password + `","name":"` + name + `"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("register request failed: %v", err)
	}
	if resp.StatusCode != 201 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("register expected 201, got %d: %s", resp.StatusCode, string(b))
	}
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	token, ok := result["token"].(string)
	if !ok || token == "" {
		t.Fatal("no token in register response")
	}
	return token
}

// LoginUser logs in and returns the auth token.
func LoginUser(t *testing.T, app *fiber.App, email, password string) string {
	t.Helper()
	body := `{"email":"` + email + `","password":"` + password + `"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("login request failed: %v", err)
	}
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("login expected 200, got %d: %s", resp.StatusCode, string(b))
	}
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	token, ok := result["token"].(string)
	if !ok || token == "" {
		t.Fatal("no token in login response")
	}
	return token
}

// AuthReq creates an HTTP request with Authorization header.
func AuthReq(method, url, token string, body io.Reader) *http.Request {
	req := httptest.NewRequest(method, url, body)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	return req
}

// ParseResponse reads and parses a JSON response body.
func ParseResponse(t *testing.T, body io.ReadCloser) map[string]interface{} {
	t.Helper()
	var result map[string]interface{}
	json.NewDecoder(body).Decode(&result)
	return result
}

// SetupApp creates a Fiber app with all routes wired up for integration testing.
func SetupApp(t *testing.T, db *gorm.DB) *fiber.App {
	t.Helper()

	middleware.SetJWTSecret(JWTSecret)
	// Set the global DB used by middleware (AuthRequired reads database.DB)
	database.SetDB(db)

	userRepo := repositories.NewUserRepository(db)
	postRepo := repositories.NewPostRepository(db)
	platformRepo := repositories.NewPlatformRepository(db)
	accountRepo := repositories.NewPlatformAccountRepository(db)
	pubRepo := repositories.NewPublicationRepository(db)

	authUC := usecases.NewAuthUseCase(userRepo, JWTSecret)
	postUC := usecases.NewPostUseCase(postRepo)
	platformUC := usecases.NewPlatformUseCase(platformRepo, accountRepo)
	pubUC := usecases.NewPublicationUseCase(pubRepo, postRepo, platformRepo, accountRepo)

	h := &routes.Handlers{
		Auth:        handlers.NewAuthHandler(authUC),
		Post:        handlers.NewPostHandler(postUC),
		Publication: handlers.NewPublicationHandler(pubUC),
		Platform:    handlers.NewPlatformHandler(platformUC),
	}

	app := fiber.New(fiber.Config{BodyLimit: 10 * 1024 * 1024})
	routes.SetupRoutes(app, h)
	return app
}