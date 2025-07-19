package config

import (
	"os"
	"testing"
)

func TestNewConfig(t *testing.T) {
	cfg := NewConfig()

	if cfg.OutputDir != "./output" {
		t.Errorf("Expected OutputDir to be './output', got %s", cfg.OutputDir)
	}

	if cfg.Parallel != 5 {
		t.Errorf("Expected Parallel to be 5, got %d", cfg.Parallel)
	}

	if cfg.Format != "pdf" {
		t.Errorf("Expected Format to be 'pdf', got %s", cfg.Format)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name      string
		config    *Config
		expectErr bool
	}{
		{
			name: "Valid config",
			config: &Config{
				Domain: "test",
				Email:  "test@example.com",
				Token:  "token123",
			},
			expectErr: false,
		},
		{
			name: "Missing domain",
			config: &Config{
				Email: "test@example.com",
				Token: "token123",
			},
			expectErr: true,
		},
		{
			name: "Missing email",
			config: &Config{
				Domain: "test",
				Token:  "token123",
			},
			expectErr: true,
		},
		{
			name: "Missing token",
			config: &Config{
				Domain: "test",
				Email:  "test@example.com",
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.expectErr && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Expected no error but got: %v", err)
			}
		})
	}
}

func TestLoadFromEnv(t *testing.T) {
	// Save original env vars
	originalDomain := os.Getenv("ZENDESK_DOMAIN")
	originalEmail := os.Getenv("ZENDESK_EMAIL")
	originalToken := os.Getenv("ZENDESK_TOKEN")

	// Clean up after test
	defer func() {
		os.Setenv("ZENDESK_DOMAIN", originalDomain)
		os.Setenv("ZENDESK_EMAIL", originalEmail)
		os.Setenv("ZENDESK_TOKEN", originalToken)
	}()

	// Set test env vars
	os.Setenv("ZENDESK_DOMAIN", "testdomain")
	os.Setenv("ZENDESK_EMAIL", "test@example.com")
	os.Setenv("ZENDESK_TOKEN", "testtoken")

	cfg := NewConfig()
	cfg.LoadFromEnv()

	if cfg.Domain != "testdomain" {
		t.Errorf("Expected Domain to be 'testdomain', got %s", cfg.Domain)
	}

	if cfg.Email != "test@example.com" {
		t.Errorf("Expected Email to be 'test@example.com', got %s", cfg.Email)
	}

	if cfg.Token != "testtoken" {
		t.Errorf("Expected Token to be 'testtoken', got %s", cfg.Token)
	}
}

func TestGetBaseURL(t *testing.T) {
	tests := []struct {
		name     string
		domain   string
		expected string
	}{
		{
			name:     "Standard Zendesk subdomain",
			domain:   "mycompany",
			expected: "https://mycompany.zendesk.com",
		},
		{
			name:     "Full Zendesk domain",
			domain:   "mycompany.zendesk.com",
			expected: "https://mycompany.zendesk.com",
		},
		{
			name:     "Custom domain",
			domain:   "support.yourcompany.com",
			expected: "https://support.yourcompany.com",
		},
		{
			name:     "Another custom domain",
			domain:   "help.mycompany.com",
			expected: "https://help.mycompany.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{Domain: tt.domain}
			actual := cfg.GetBaseURL()

			if actual != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, actual)
			}
		})
	}
}
