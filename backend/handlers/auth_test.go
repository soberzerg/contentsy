package handlers_test

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"contentsy/testutil"
)

func TestSetupStatus_NoUsers(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	req := httptest.NewRequest("GET", "/api/v1/auth/setup-status", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	result := testutil.ParseResponse(t, resp.Body)
	if result["needs_setup"] != true {
		t.Errorf("expected needs_setup=true, got %v", result["needs_setup"])
	}
}

func TestSetupStatus_WithUsers(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	testutil.RegisterUser(t, app, "admin@test.com", "password123", "Admin")

	req := httptest.NewRequest("GET", "/api/v1/auth/setup-status", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	result := testutil.ParseResponse(t, resp.Body)
	if result["needs_setup"] != false {
		t.Errorf("expected needs_setup=false, got %v", result["needs_setup"])
	}
}

func TestRegister_FirstUser_CreatesAdmin(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	body := `{"email":"admin@test.com","password":"password123","name":"Admin"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 201 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 201, got %d: %s", resp.StatusCode, string(b))
	}
	result := testutil.ParseResponse(t, resp.Body)
	if result["token"] == nil || result["token"] == "" {
		t.Error("expected token in response")
	}
	user, ok := result["user"].(map[string]interface{})
	if !ok {
		t.Fatal("expected user object in response")
	}
	if user["role"] != "admin" {
		t.Errorf("expected role=admin, got %v", user["role"])
	}
	if user["access_status"] != "active" {
		t.Errorf("expected access_status=active, got %v", user["access_status"])
	}
}

func TestRegister_SecondUser_CreatesTrialing(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	// First user becomes admin
	testutil.RegisterUser(t, app, "admin@test.com", "password123", "Admin")

	// Second user gets trialing status
	body := `{"email":"user2@test.com","password":"password123","name":"User 2"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 201 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 201, got %d: %s", resp.StatusCode, string(b))
	}
	result := testutil.ParseResponse(t, resp.Body)
	user := result["user"].(map[string]interface{})
	if user["role"] != "user" {
		t.Errorf("expected role=user, got %v", user["role"])
	}
	if user["access_status"] != "trialing" {
		t.Errorf("expected access_status=trialing, got %v", user["access_status"])
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	testutil.RegisterUser(t, app, "admin@test.com", "password123", "Admin")

	body := `{"email":"admin@test.com","password":"password456","name":"Another"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 409 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 409, got %d: %s", resp.StatusCode, string(b))
	}
}

func TestRegister_InvalidInput(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	tests := []struct {
		name string
		body string
	}{
		{"missing email", `{"password":"123","name":"Test"}`},
		{"missing password", `{"email":"test@test.com","name":"Test"}`},
		{"missing name", `{"email":"test@test.com","password":"123"}`},
		{"empty body", `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req, -1)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			if resp.StatusCode != 400 {
				t.Errorf("expected 400, got %d", resp.StatusCode)
			}
		})
	}
}

func TestLogin_ValidCredentials(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	testutil.RegisterUser(t, app, "admin@test.com", "password123", "Admin")

	token := testutil.LoginUser(t, app, "admin@test.com", "password123")
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

func TestLogin_InvalidPassword(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	testutil.RegisterUser(t, app, "admin@test.com", "password123", "Admin")

	body := `{"email":"admin@test.com","password":"wrongpassword"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestLogin_NonExistentUser(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	body := `{"email":"nosuch@test.com","password":"password123"}`
	req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}