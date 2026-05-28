package handlers_test

import (
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"contentsy/testutil"

	"github.com/gofiber/fiber/v2"
)

// createPost creates a draft post and returns its ID.
func createPost(t *testing.T, app *fiber.App, token, title string) uint {
	t.Helper()
	body := fmt.Sprintf(`{"title":%q,"content":"content","type":"text","status":"draft"}`, title)
	req := testutil.AuthReq("POST", "/api/v1/posts/", token, strings.NewReader(body))
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("create post request failed: %v", err)
	}
	if resp.StatusCode != 201 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("create post expected 201, got %d: %s", resp.StatusCode, string(b))
	}
	result := testutil.ParseResponse(t, resp.Body)
	post := result["post"].(map[string]interface{})
	return uint(post["id"].(float64))
}

// createPlatform creates a platform and returns its ID.
func createPlatform(t *testing.T, app *fiber.App, token, name, code string) uint {
	t.Helper()
	body := fmt.Sprintf(`{"name":%q,"code":%q}`, name, code)
	req := testutil.AuthReq("POST", "/api/v1/platforms/", token, strings.NewReader(body))
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("create platform request failed: %v", err)
	}
	if resp.StatusCode != 201 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("create platform expected 201, got %d: %s", resp.StatusCode, string(b))
	}
	result := testutil.ParseResponse(t, resp.Body)
	platform := result["platform"].(map[string]interface{})
	return uint(platform["id"].(float64))
}

// createAccount creates a platform account and returns its ID.
func createAccount(t *testing.T, app *fiber.App, token string, platformID uint) uint {
	t.Helper()
	body := fmt.Sprintf(`{"platform_id":%d,"username":"acct","access_token":"tok","is_active":true}`, platformID)
	req := testutil.AuthReq("POST", "/api/v1/accounts/", token, strings.NewReader(body))
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("create account request failed: %v", err)
	}
	if resp.StatusCode != 201 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("create account expected 201, got %d: %s", resp.StatusCode, string(b))
	}
	result := testutil.ParseResponse(t, resp.Body)
	account := result["account"].(map[string]interface{})
	return uint(account["id"].(float64))
}

func TestListPublications_Empty(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	token := testutil.RegisterUser(t, app, "user@test.com", "password123", "User")

	req := testutil.AuthReq("GET", "/api/v1/publications/", token, nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	result := testutil.ParseResponse(t, resp.Body)
	publications := result["publications"].([]interface{})
	if len(publications) != 0 {
		t.Errorf("expected 0 publications, got %d", len(publications))
	}
	if total := result["total"].(float64); total != 0 {
		t.Errorf("expected total 0, got %v", total)
	}
}

func TestListPublications_WithData(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	token := testutil.RegisterUser(t, app, "user@test.com", "password123", "User")
	postID := createPost(t, app, token, "Schedulable Post")
	platformID := createPlatform(t, app, token, "Telegram", "telegram")
	accountID := createAccount(t, app, token, platformID)

	// Schedule a publication so the list has data.
	scheduledAt := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	scheduleBody := fmt.Sprintf(`{"post_id":%d,"platform_id":%d,"platform_account_id":%d,"scheduled_at":%q}`, postID, platformID, accountID, scheduledAt)
	scheduleReq := testutil.AuthReq("POST", "/api/v1/publications/schedule", token, strings.NewReader(scheduleBody))
	if _, err := app.Test(scheduleReq, -1); err != nil {
		t.Fatalf("schedule request failed: %v", err)
	}

	req := testutil.AuthReq("GET", "/api/v1/publications/", token, nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	result := testutil.ParseResponse(t, resp.Body)
	publications := result["publications"].([]interface{})
	if len(publications) != 1 {
		t.Errorf("expected 1 publication, got %d", len(publications))
	}
	if total := result["total"].(float64); total != 1 {
		t.Errorf("expected total 1, got %v", total)
	}
}

func TestSchedulePost_Valid(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	token := testutil.RegisterUser(t, app, "user@test.com", "password123", "User")
	postID := createPost(t, app, token, "To Schedule")
	platformID := createPlatform(t, app, token, "Telegram", "telegram")
	accountID := createAccount(t, app, token, platformID)

	scheduledAt := time.Now().Add(48 * time.Hour).Format(time.RFC3339)
	body := fmt.Sprintf(`{"post_id":%d,"platform_id":%d,"platform_account_id":%d,"scheduled_at":%q}`, postID, platformID, accountID, scheduledAt)
	req := testutil.AuthReq("POST", "/api/v1/publications/schedule", token, strings.NewReader(body))
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 201 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 201, got %d: %s", resp.StatusCode, string(b))
	}
	result := testutil.ParseResponse(t, resp.Body)
	pub := result["publication"].(map[string]interface{})
	if pub["status"] != "scheduled" {
		t.Errorf("expected status 'scheduled', got %v", pub["status"])
	}
	if uint(pub["post_id"].(float64)) != postID {
		t.Errorf("expected post_id %d, got %v", postID, pub["post_id"])
	}
}

func TestSchedulePost_Invalid(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	token := testutil.RegisterUser(t, app, "user5@test.com", "password123", "User")
	postID := createPost(t, app, token, "Bad Schedule")
	platformID := createPlatform(t, app, token, "Telegram", "telegram")

	// Malformed scheduled_at (not RFC3339) -> ErrInvalidInput -> 400.
	body := fmt.Sprintf(`{"post_id":%d,"platform_id":%d,"scheduled_at":"not-a-date"}`, postID, platformID)
	req := testutil.AuthReq("POST", "/api/v1/publications/schedule", token, strings.NewReader(body))
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 400 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 400, got %d: %s", resp.StatusCode, string(b))
	}
}

func TestPublishNow_Valid(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	token := testutil.RegisterUser(t, app, "user@test.com", "password123", "User")
	postID := createPost(t, app, token, "To Publish")
	platformID := createPlatform(t, app, token, "Telegram", "telegram")
	accountID := createAccount(t, app, token, platformID)

	body := fmt.Sprintf(`{"post_id":%d,"platform_id":%d,"platform_account_id":%d}`, postID, platformID, accountID)
	req := testutil.AuthReq("POST", "/api/v1/publications/publish-now", token, strings.NewReader(body))
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 200, got %d: %s", resp.StatusCode, string(b))
	}
	result := testutil.ParseResponse(t, resp.Body)
	pub := result["publication"].(map[string]interface{})
	if pub["status"] != "published" {
		t.Errorf("expected status 'published', got %v", pub["status"])
	}
	if pub["published_at"] == nil {
		t.Error("expected published_at to be set")
	}
}

func TestPublishNow_AlreadyPublished(t *testing.T) {
	db := testutil.SetupTestDB(t)
	app := testutil.SetupApp(t, db)

	token := testutil.RegisterUser(t, app, "user@test.com", "password123", "User")
	postID := createPost(t, app, token, "Publish Twice")
	platformID := createPlatform(t, app, token, "Telegram", "telegram")
	accountID := createAccount(t, app, token, platformID)

	body := fmt.Sprintf(`{"post_id":%d,"platform_id":%d,"platform_account_id":%d}`, postID, platformID, accountID)

	// First publish marks the post published.
	req1 := testutil.AuthReq("POST", "/api/v1/publications/publish-now", token, strings.NewReader(body))
	resp1, err := app.Test(req1, -1)
	if err != nil {
		t.Fatalf("first publish request failed: %v", err)
	}
	if resp1.StatusCode != 200 {
		b, _ := io.ReadAll(resp1.Body)
		t.Fatalf("first publish expected 200, got %d: %s", resp1.StatusCode, string(b))
	}

	// Publishing an already-published post is not guarded: it succeeds again
	// and creates a second publication record.
	req2 := testutil.AuthReq("POST", "/api/v1/publications/publish-now", token, strings.NewReader(body))
	resp2, err := app.Test(req2, -1)
	if err != nil {
		t.Fatalf("second publish request failed: %v", err)
	}
	if resp2.StatusCode != 200 {
		b, _ := io.ReadAll(resp2.Body)
		t.Fatalf("second publish expected 200, got %d: %s", resp2.StatusCode, string(b))
	}

	// Both publishes should be recorded.
	listReq := testutil.AuthReq("GET", "/api/v1/publications/", token, nil)
	listResp, err := app.Test(listReq, -1)
	if err != nil {
		t.Fatalf("list request failed: %v", err)
	}
	listResult := testutil.ParseResponse(t, listResp.Body)
	if total := listResult["total"].(float64); total != 2 {
		t.Errorf("expected total 2 publications, got %v", total)
	}
}
