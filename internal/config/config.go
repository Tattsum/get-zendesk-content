package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	Domain    string
	Email     string
	Token     string
	OutputDir string
	Parallel  int
	Verbose   bool

	// Optional filters
	SectionID *int
	ArticleID *int
	Format    string
}

func NewConfig() *Config {
	return &Config{
		OutputDir: "./output",
		Parallel:  5,
		Format:    "pdf",
	}
}

func (c *Config) Validate() error {
	if c.Domain == "" {
		return fmt.Errorf("domain is required")
	}
	if c.Email == "" {
		return fmt.Errorf("email is required")
	}
	if c.Token == "" {
		return fmt.Errorf("token is required")
	}
	return nil
}

func (c *Config) LoadFromEnv() {
	if domain := os.Getenv("ZENDESK_DOMAIN"); domain != "" {
		c.Domain = domain
	}
	if email := os.Getenv("ZENDESK_EMAIL"); email != "" {
		c.Email = email
	}
	if token := os.Getenv("ZENDESK_TOKEN"); token != "" {
		c.Token = token
	}
}

func (c *Config) GetBaseURL() string {
	// Check if the domain already contains zendesk.com or is a custom domain
	if strings.Contains(c.Domain, ".zendesk.com") {
		// Domain already includes zendesk.com, use as-is
		return fmt.Sprintf("https://%s", c.Domain)
	} else if strings.Contains(c.Domain, ".") {
		// Looks like a custom domain (e.g., support.yourcompany.com)
		return fmt.Sprintf("https://%s", c.Domain)
	} else {
		// Standard Zendesk subdomain
		return fmt.Sprintf("https://%s.zendesk.com", c.Domain)
	}
}
