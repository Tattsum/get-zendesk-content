package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestArticleJSONMarshaling(t *testing.T) {
	article := Article{
		ID:         12345,
		Title:      "Test Article",
		Body:       "<p>Test content</p>",
		SectionID:  67890,
		Locale:     "en-us",
		CreatedAt:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt:  time.Date(2023, 1, 2, 14, 30, 0, 0, time.UTC),
		LabelNames: []string{"test", "example"},
		Draft:      false,
		VoteSum:    10,
		VoteCount:  5,
	}

	// Test marshaling
	data, err := json.Marshal(article)
	if err != nil {
		t.Fatalf("Failed to marshal article: %v", err)
	}

	// Test unmarshaling
	var unmarshaled Article
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal article: %v", err)
	}

	// Verify key fields
	if unmarshaled.ID != article.ID {
		t.Errorf("Expected ID %d, got %d", article.ID, unmarshaled.ID)
	}

	if unmarshaled.Title != article.Title {
		t.Errorf("Expected title %s, got %s", article.Title, unmarshaled.Title)
	}

	if unmarshaled.SectionID != article.SectionID {
		t.Errorf("Expected section ID %d, got %d", article.SectionID, unmarshaled.SectionID)
	}

	if len(unmarshaled.LabelNames) != len(article.LabelNames) {
		t.Errorf("Expected %d labels, got %d", len(article.LabelNames), len(unmarshaled.LabelNames))
	}
}

func TestArticleResponseJSONMarshaling(t *testing.T) {
	response := ArticleResponse{
		Article: Article{
			ID:    12345,
			Title: "Test Article",
		},
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal article response: %v", err)
	}

	var unmarshaled ArticleResponse
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal article response: %v", err)
	}

	if unmarshaled.Article.ID != response.Article.ID {
		t.Errorf("Expected article ID %d, got %d", response.Article.ID, unmarshaled.Article.ID)
	}
}

func TestArticlesResponseJSONMarshaling(t *testing.T) {
	nextPage := "https://example.zendesk.com/api/v2/help_center/articles?page=2"

	response := ArticlesResponse{
		Articles: []Article{
			{ID: 1, Title: "Article 1"},
			{ID: 2, Title: "Article 2"},
		},
		Page:      "1",
		PageCount: 5,
		PerPage:   100,
		Count:     500,
		NextPage:  &nextPage,
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Failed to marshal articles response: %v", err)
	}

	var unmarshaled ArticlesResponse
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal articles response: %v", err)
	}

	if len(unmarshaled.Articles) != 2 {
		t.Errorf("Expected 2 articles, got %d", len(unmarshaled.Articles))
	}

	if unmarshaled.Articles[0].ID != 1 {
		t.Errorf("Expected first article ID 1, got %d", unmarshaled.Articles[0].ID)
	}

	if unmarshaled.NextPage == nil || *unmarshaled.NextPage != nextPage {
		t.Errorf("Expected next page URL %s, got %v", nextPage, unmarshaled.NextPage)
	}
}

func TestSectionJSONMarshaling(t *testing.T) {
	section := Section{
		ID:         12345,
		Name:       "Test Section",
		CategoryID: 67890,
		Position:   1,
		Sorting:    "manual",
		CreatedAt:  time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
	}

	data, err := json.Marshal(section)
	if err != nil {
		t.Fatalf("Failed to marshal section: %v", err)
	}

	var unmarshaled Section
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal section: %v", err)
	}

	if unmarshaled.ID != section.ID {
		t.Errorf("Expected ID %d, got %d", section.ID, unmarshaled.ID)
	}

	if unmarshaled.CategoryID != section.CategoryID {
		t.Errorf("Expected category ID %d, got %d", section.CategoryID, unmarshaled.CategoryID)
	}
}

func TestCategoryJSONMarshaling(t *testing.T) {
	category := Category{
		ID:          12345,
		Name:        "Test Category",
		Description: "Test description",
		Position:    1,
		CreatedAt:   time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC),
	}

	data, err := json.Marshal(category)
	if err != nil {
		t.Fatalf("Failed to marshal category: %v", err)
	}

	var unmarshaled Category
	if err := json.Unmarshal(data, &unmarshaled); err != nil {
		t.Fatalf("Failed to unmarshal category: %v", err)
	}

	if unmarshaled.ID != category.ID {
		t.Errorf("Expected ID %d, got %d", category.ID, unmarshaled.ID)
	}

	if unmarshaled.Name != category.Name {
		t.Errorf("Expected name %s, got %s", category.Name, unmarshaled.Name)
	}
}
