package zendesk

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Tattsum/get-zendesk-content/internal/config"
	"github.com/Tattsum/get-zendesk-content/pkg/models"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	authHeader string
}

func NewClient(cfg *config.Config) *Client {
	authString := fmt.Sprintf("%s/token:%s", cfg.Email, cfg.Token)
	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte(authString))

	// Create HTTP client with better TLS configuration
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
			// Enable modern cipher suites
			CipherSuites: []uint16{
				tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
				tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
				tls.TLS_RSA_WITH_AES_256_GCM_SHA384,
				tls.TLS_RSA_WITH_AES_128_GCM_SHA256,
			},
		},
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &Client{
		httpClient: &http.Client{
			Timeout:   30 * time.Second,
			Transport: transport,
		},
		baseURL:    cfg.GetBaseURL(),
		authHeader: authHeader,
	}
}

func (c *Client) makeRequest(endpoint string) ([]byte, error) {
	url := fmt.Sprintf("%s%s", c.baseURL, endpoint)

	req, err := http.NewRequest("GET", url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request for URL %s: %w", url, err)
	}

	req.Header.Set("Authorization", c.authHeader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "zendesk-pdf-exporter/1.0")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request to %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			return nil, fmt.Errorf("API request failed with status %d and could not read response body: %w", resp.StatusCode, readErr) //nolint:lll
		}
		return nil, fmt.Errorf("API request to %s failed with status %d: %s", url, resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body from %s: %w", url, err)
	}

	return body, nil
}

func (c *Client) GetAllArticles() ([]models.Article, error) {
	var allArticles []models.Article
	nextPage := "/api/v2/help_center/articles?page[size]=100"
	pageCount := 0

	for nextPage != "" {
		pageCount++
		body, err := c.makeRequest(nextPage)
		if err != nil {
			return nil, err
		}

		var response models.ArticlesResponse
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("failed to unmarshal articles response: %w", err)
		}

		allArticles = append(allArticles, response.Articles...)

		// Use cursor-based pagination
		if response.Meta.HasMore && response.Links.Next != nil && *response.Links.Next != "" {
			nextPage = *response.Links.Next
			// If it's a full URL, extract just the path
			if strings.HasPrefix(nextPage, "http") {
				if u, err := url.Parse(nextPage); err == nil {
					nextPage = u.Path + "?" + u.RawQuery
				}
			}
		} else {
			nextPage = ""
		}

		// Rate limiting - be respectful to Zendesk API
		time.Sleep(200 * time.Millisecond)
	}

	return allArticles, nil
}

func (c *Client) GetArticlesBySection(sectionID int) ([]models.Article, error) {
	var allArticles []models.Article
	nextPage := fmt.Sprintf("/api/v2/help_center/sections/%d/articles?page[size]=100", sectionID)

	for nextPage != "" {
		body, err := c.makeRequest(nextPage)
		if err != nil {
			return nil, err
		}

		var response models.ArticlesResponse
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("failed to unmarshal articles response: %w", err)
		}

		allArticles = append(allArticles, response.Articles...)

		if response.NextPage != nil {
			nextPage = *response.NextPage
			if len(nextPage) > len(c.baseURL) && nextPage[:len(c.baseURL)] == c.baseURL {
				nextPage = nextPage[len(c.baseURL):]
			}
		} else {
			nextPage = ""
		}

		time.Sleep(200 * time.Millisecond)
	}

	return allArticles, nil
}

func (c *Client) GetArticle(articleID int) (*models.Article, error) {
	endpoint := fmt.Sprintf("/api/v2/help_center/articles/%d", articleID)

	body, err := c.makeRequest(endpoint)
	if err != nil {
		return nil, err
	}

	var response models.ArticleResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal article response: %w", err)
	}

	return &response.Article, nil
}

func (c *Client) GetSections() ([]models.Section, error) {
	var allSections []models.Section
	nextPage := "/api/v2/help_center/sections?page[size]=100"

	for nextPage != "" {
		body, err := c.makeRequest(nextPage)
		if err != nil {
			return nil, err
		}

		var response models.SectionsResponse
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("failed to unmarshal sections response: %w", err)
		}

		allSections = append(allSections, response.Sections...)

		if response.NextPage != nil {
			nextPage = *response.NextPage
			if len(nextPage) > len(c.baseURL) && nextPage[:len(c.baseURL)] == c.baseURL {
				nextPage = nextPage[len(c.baseURL):]
			}
		} else {
			nextPage = ""
		}

		time.Sleep(200 * time.Millisecond)
	}

	return allSections, nil
}

func (c *Client) GetCategories() ([]models.Category, error) {
	var allCategories []models.Category
	nextPage := "/api/v2/help_center/categories?page[size]=100"

	for nextPage != "" {
		body, err := c.makeRequest(nextPage)
		if err != nil {
			return nil, err
		}

		var response models.CategoriesResponse
		if err := json.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("failed to unmarshal categories response: %w", err)
		}

		allCategories = append(allCategories, response.Categories...)

		if response.NextPage != nil {
			nextPage = *response.NextPage
			if len(nextPage) > len(c.baseURL) && nextPage[:len(c.baseURL)] == c.baseURL {
				nextPage = nextPage[len(c.baseURL):]
			}
		} else {
			nextPage = ""
		}

		time.Sleep(200 * time.Millisecond)
	}

	return allCategories, nil
}
