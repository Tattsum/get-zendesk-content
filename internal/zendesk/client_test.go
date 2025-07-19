package zendesk

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tattsum/get-zendesk-content/internal/config"
	"github.com/Tattsum/get-zendesk-content/pkg/models"
)

func TestNewClient(t *testing.T) {
	cfg := &config.Config{
		Domain: "testdomain",
		Email:  "test@example.com",
		Token:  "testtoken",
	}

	client := NewClient(cfg)

	if client == nil {
		t.Fatal("Expected client to be created")
	}

	if client.baseURL != "https://testdomain.zendesk.com" {
		t.Errorf("Expected baseURL to be https://testdomain.zendesk.com, got %s", client.baseURL)
	}

	// Check auth header format (should be base64 encoded)
	if client.authHeader == "" {
		t.Error("Expected authHeader to be set")
	}

	if len(client.authHeader) < 10 {
		t.Error("Expected authHeader to be properly formatted")
	}
}

func TestMakeRequest(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check auth header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			t.Error("Expected Authorization header")
		}

		// Check other headers
		if r.Header.Get("Content-Type") != "application/json" {
			t.Error("Expected Content-Type: application/json")
		}

		if r.Header.Get("User-Agent") != "zendesk-pdf-exporter/1.0" {
			t.Error("Expected User-Agent header")
		}

		// Return test response
		response := map[string]interface{}{
			"test": "response",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := &config.Config{
		Domain: "testdomain",
		Email:  "test@example.com",
		Token:  "testtoken",
	}

	client := NewClient(cfg)
	client.baseURL = server.URL

	body, err := client.makeRequest("/test-endpoint")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["test"] != "response" {
		t.Error("Expected test response")
	}
}

func TestMakeRequestError(t *testing.T) {
	// Create test server that returns error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("Unauthorized"))
	}))
	defer server.Close()

	cfg := &config.Config{
		Domain: "testdomain",
		Email:  "test@example.com",
		Token:  "testtoken",
	}

	client := NewClient(cfg)
	client.baseURL = server.URL

	_, err := client.makeRequest("/test-endpoint")
	if err == nil {
		t.Fatal("Expected error for unauthorized request")
	}

	if !contains(err.Error(), "401") {
		t.Errorf("Expected error message to contain status code, got: %v", err)
	}
}

func TestGetArticle(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/help_center/articles/12345" {
			t.Errorf("Expected path /api/v2/help_center/articles/12345, got %s", r.URL.Path)
		}

		response := models.ArticleResponse{
			Article: models.Article{
				ID:    12345,
				Title: "Test Article",
				Body:  "<p>Test content</p>",
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	cfg := &config.Config{
		Domain: "testdomain",
		Email:  "test@example.com",
		Token:  "testtoken",
	}

	client := NewClient(cfg)
	client.baseURL = server.URL

	article, err := client.GetArticle(12345)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if article.ID != 12345 {
		t.Errorf("Expected article ID 12345, got %d", article.ID)
	}

	if article.Title != "Test Article" {
		t.Errorf("Expected title 'Test Article', got %s", article.Title)
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
			containsAtIndex(s, substr))))
}

func containsAtIndex(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
