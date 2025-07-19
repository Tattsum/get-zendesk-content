package pdf

import (
	"strings"
	"testing"
	"time"

	"github.com/Tattsum/get-zendesk-content/pkg/models"
)

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"normal filename", "normal filename"},
		{"file<name>", "file_name_"},
		{"file:name", "file_name"},
		{"file/name", "file_name"},
		{"file\\name", "file_name"},
		{"file|name", "file_name"},
		{"file?name", "file_name"},
		{"file*name", "file_name"},
		{"file\"name", "file_name"},
		{"  spaced  ", "spaced"},
		{"", "untitled"},
		{strings.Repeat("a", 250), strings.Repeat("a", 200)},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := SanitizeFilename(tt.input)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestCreateHTMLDocument(t *testing.T) {
	converter := &Converter{}

	article := models.Article{
		ID:        12345,
		Title:     "Test Article",
		Body:      "<h2>Test Content</h2><p>This is a test article.</p>",
		Locale:    "en-us",
		CreatedAt: time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2023, 1, 2, 14, 30, 0, 0, time.UTC),
	}

	html := converter.createHTMLDocument(article)

	// Check if HTML contains expected elements
	expectedElements := []string{
		"<!DOCTYPE html>",
		"<title>Test Article</title>",
		"<h1>Test Article</h1>",
		"Article ID:</strong> 12345",
		"<h2>Test Content</h2>",
		"<p>This is a test article.</p>",
		"en-us",
	}

	for _, element := range expectedElements {
		if !strings.Contains(html, element) {
			t.Errorf("Expected HTML to contain %q", element)
		}
	}
}

func TestCleanHTML(t *testing.T) {
	converter := &Converter{}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Remove script tags",
			input:    `<p>Content</p><script>alert('bad');</script><p>More content</p>`,
			expected: `<p>Content</p><p>More content</p>`,
		},
		{
			name:     "Remove style attributes",
			input:    `<p style="color: red;">Content</p>`,
			expected: `<p>Content</p>`,
		},
		{
			name:     "Case insensitive script removal",
			input:    `<SCRIPT>bad code</SCRIPT><p>Good content</p>`,
			expected: `<p>Good content</p>`,
		},
		{
			name:     "Normal HTML unchanged",
			input:    `<h1>Title</h1><p>Paragraph</p><ul><li>Item</li></ul>`,
			expected: `<h1>Title</h1><p>Paragraph</p><ul><li>Item</li></ul>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := converter.cleanHTML(tt.input)
			if result != tt.expected {
				t.Errorf("Expected %q, got %q", tt.expected, result)
			}
		})
	}
}
