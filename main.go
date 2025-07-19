package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/Tattsum/get-zendesk-content/internal/config"
	"github.com/Tattsum/get-zendesk-content/internal/logger"
	"github.com/Tattsum/get-zendesk-content/internal/pdf"
	"github.com/Tattsum/get-zendesk-content/internal/zendesk"
	"github.com/Tattsum/get-zendesk-content/pkg/models"
)

func main() {
	// Parse command line flags
	cfg := config.NewConfig()

	flag.StringVar(&cfg.Domain, "domain", "", "Zendesk domain (required)")
	flag.StringVar(&cfg.Email, "email", "", "User email address (required)")
	flag.StringVar(&cfg.Token, "token", "", "API token (required)")
	flag.StringVar(&cfg.OutputDir, "output-dir", cfg.OutputDir, "Output directory")
	flag.IntVar(&cfg.Parallel, "parallel", cfg.Parallel, "Number of parallel workers")
	flag.BoolVar(&cfg.Verbose, "verbose", false, "Enable verbose logging")
	flag.StringVar(&cfg.Format, "format", cfg.Format, "Output format (pdf, html, markdown)")

	var sectionID string
	var articleID string
	flag.StringVar(&sectionID, "section-id", "", "Specific section ID to download")
	flag.StringVar(&articleID, "article-id", "", "Specific article ID to download")

	showHelp := flag.Bool("help", false, "Show help message")
	flag.Parse()

	if *showHelp {
		printUsage()
		return
	}

	// Parse optional IDs
	if sectionID != "" {
		if id, err := strconv.Atoi(sectionID); err == nil {
			cfg.SectionID = &id
		} else {
			fmt.Fprintf(os.Stderr, "Error: Invalid section ID: %s\n", sectionID)
			os.Exit(1)
		}
	}

	if articleID != "" {
		if id, err := strconv.Atoi(articleID); err == nil {
			cfg.ArticleID = &id
		} else {
			fmt.Fprintf(os.Stderr, "Error: Invalid article ID: %s\n", articleID)
			os.Exit(1)
		}
	}

	// Load configuration from environment variables
	cfg.LoadFromEnv()

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		printUsage()
		os.Exit(1)
	}

	// Initialize logger
	log := logger.New(cfg.Verbose)

	log.Info("Using Zendesk API base URL: %s", cfg.GetBaseURL())

	// Initialize Zendesk client
	client := zendesk.NewClient(cfg)

	// Initialize PDF converter
	converter, err := pdf.NewConverter()
	if err != nil {
		log.Fatal("Failed to initialize PDF converter: %v", err)
	}
	defer converter.Close()

	// Get articles based on configuration
	var articles []models.Article
	var sections []models.Section
	var categories []models.Category

	if cfg.ArticleID != nil {
		// Get single article
		log.Info("Fetching article ID: %d", *cfg.ArticleID)
		article, err := client.GetArticle(*cfg.ArticleID)
		if err != nil {
			converter.Close()
			log.Fatal("Failed to get article: %v", err)
		}
		articles = []models.Article{*article}
	} else if cfg.SectionID != nil {
		// Get articles from specific section
		log.Info("Fetching articles from section ID: %d", *cfg.SectionID)
		articles, err = client.GetArticlesBySection(*cfg.SectionID)
		if err != nil {
			converter.Close()
			log.Fatal("Failed to get articles from section: %v", err)
		}
	} else {
		// Get all articles, sections, and categories
		log.Info("Fetching all articles...")
		articles, err = client.GetAllArticles()
		if err != nil {
			converter.Close()
			log.Fatal("Failed to get articles: %v", err)
		}

		log.Info("Fetching sections...")
		sections, err = client.GetSections()
		if err != nil {
			converter.Close()
			log.Fatal("Failed to get sections: %v", err)
		}

		log.Info("Fetching categories...")
		categories, err = client.GetCategories()
		if err != nil {
			converter.Close()
			log.Fatal("Failed to get categories: %v", err)
		}
	}

	log.Info("Found %d articles to process", len(articles))

	// Create lookup maps for sections and categories
	sectionMap := make(map[int]models.Section)
	categoryMap := make(map[int]models.Category)

	for _, section := range sections {
		sectionMap[section.ID] = section
	}

	for _, category := range categories {
		categoryMap[category.ID] = category
	}

	// Log section and article counts
	log.Info("Found %d sections and %d categories", len(sections), len(categories))

	// Process articles with workers
	processArticles(articles, sectionMap, categoryMap, cfg, converter, log)

	log.Info("Processing completed successfully!")
}

func processArticles(articles []models.Article, sectionMap map[int]models.Section, categoryMap map[int]models.Category, cfg *config.Config, converter *pdf.Converter, log *logger.Logger) { //nolint:lll
	// Create worker pool
	articleChan := make(chan models.Article, len(articles))
	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < cfg.Parallel; i++ {
		wg.Add(1)
		go func(_ int) {
			defer wg.Done()
			for article := range articleChan {
				if err := processArticle(article, sectionMap, categoryMap, cfg, converter, log); err != nil {
					log.Error("Failed to process article %d: %v", article.ID, err)
				}
			}
		}(i)
	}

	// Send articles to workers
	go func() {
		defer close(articleChan)
		for i, article := range articles {
			log.Progress(i+1, len(articles), article.Title)
			articleChan <- article
		}
	}()

	// Wait for all workers to complete
	wg.Wait()
}

func processArticle(article models.Article, sectionMap map[int]models.Section, categoryMap map[int]models.Category, cfg *config.Config, converter *pdf.Converter, log *logger.Logger) error { //nolint:lll
	// Check if this article also serves as a section (has child sections or articles)
	isAlsoSection := checkIfArticleIsAlsoSection(article, sectionMap)

	// Determine output path for the article PDF
	outputPath := buildOutputPath(article, sectionMap, categoryMap, cfg)

	// Convert to PDF
	if cfg.Format == "pdf" {
		err := converter.ConvertToPDF(article, outputPath)
		if err != nil {
			return err
		}

		// If this article also serves as a section, create a directory structure
		if isAlsoSection {
			dirPath := buildDirectoryPath(article, sectionMap, categoryMap, cfg)
			if err := os.MkdirAll(dirPath, 0755); err != nil {
				log.Error("Failed to create directory for article-section %d: %v", article.ID, err)
			} else if cfg.Verbose {
				log.Info("Created directory for article-section: %s", pdf.SanitizeFilename(article.Title))
			}
		}

		return nil
	}

	// TODO: Implement other formats (html, markdown) if needed
	return fmt.Errorf("unsupported format: %s", cfg.Format)
}

func buildOutputPath(article models.Article, sectionMap map[int]models.Section, categoryMap map[int]models.Category, cfg *config.Config) string { //nolint:lll
	// Build section hierarchy path
	sectionPath := buildSectionHierarchy(article.SectionID, sectionMap)

	// Get category name
	var categoryName string
	if section, exists := sectionMap[article.SectionID]; exists {
		if category, exists := categoryMap[section.CategoryID]; exists {
			categoryName = pdf.SanitizeFilename(category.Name)
		}
	}

	// Build directory path
	var dirPath string
	if categoryName != "" && len(sectionPath) > 0 {
		// Category + hierarchical sections
		pathElements := []string{cfg.OutputDir, categoryName}
		pathElements = append(pathElements, sectionPath...)
		dirPath = filepath.Join(pathElements...)
	} else if len(sectionPath) > 0 {
		// Only hierarchical sections
		pathElements := []string{cfg.OutputDir}
		pathElements = append(pathElements, sectionPath...)
		dirPath = filepath.Join(pathElements...)
	} else {
		// Uncategorized
		dirPath = filepath.Join(cfg.OutputDir, "uncategorized")
	}

	// Build filename
	filename := fmt.Sprintf("%s.pdf", pdf.SanitizeFilename(article.Title))

	return filepath.Join(dirPath, filename)
}

// checkIfArticleIsAlsoSection checks if an article ID corresponds to a section name or has child relationships
func checkIfArticleIsAlsoSection(article models.Article, sectionMap map[int]models.Section) bool {
	// Check if any section has this article's title or similar naming pattern
	for _, section := range sectionMap {
		// Check if section name matches article title (potential article-section hybrid)
		if strings.Contains(strings.ToLower(section.Name), strings.ToLower(article.Title)) ||
			strings.Contains(strings.ToLower(article.Title), strings.ToLower(section.Name)) {
			return true
		}

		// Check if this article's section ID is referenced as a parent by other sections
		if section.ParentSectionID != nil && *section.ParentSectionID == article.SectionID {
			return true
		}
	}

	// Additional logic: if article has certain keywords that suggest it's a container
	containerKeywords := []string{"一覧", "ガイド", "マニュアル", "目次", "インデックス", "概要"}
	for _, keyword := range containerKeywords {
		if strings.Contains(article.Title, keyword) {
			return true
		}
	}

	return false
}

// buildDirectoryPath creates a directory path for articles that also serve as sections
func buildDirectoryPath(article models.Article, sectionMap map[int]models.Section, categoryMap map[int]models.Category, cfg *config.Config) string { //nolint:lll
	// Build section hierarchy path
	sectionPath := buildSectionHierarchy(article.SectionID, sectionMap)

	// Get category name
	var categoryName string
	if section, exists := sectionMap[article.SectionID]; exists {
		if category, exists := categoryMap[section.CategoryID]; exists {
			categoryName = pdf.SanitizeFilename(category.Name)
		}
	}

	// Build directory path with article name as the final directory
	var dirPath string
	if categoryName != "" && len(sectionPath) > 0 {
		// Category + hierarchical sections + article as directory
		pathElements := []string{cfg.OutputDir, categoryName}
		pathElements = append(pathElements, sectionPath...)
		pathElements = append(pathElements, pdf.SanitizeFilename(article.Title))
		dirPath = filepath.Join(pathElements...)
	} else if len(sectionPath) > 0 {
		// Only hierarchical sections + article as directory
		pathElements := []string{cfg.OutputDir}
		pathElements = append(pathElements, sectionPath...)
		pathElements = append(pathElements, pdf.SanitizeFilename(article.Title))
		dirPath = filepath.Join(pathElements...)
	} else {
		// Uncategorized + article as directory
		dirPath = filepath.Join(cfg.OutputDir, "uncategorized", pdf.SanitizeFilename(article.Title))
	}

	return dirPath
}

// buildSectionHierarchy recursively builds the section path from parent to child
func buildSectionHierarchy(sectionID int, sectionMap map[int]models.Section) []string {
	section, exists := sectionMap[sectionID]
	if !exists {
		return []string{}
	}

	var path []string

	// If this section has a parent, get the parent path first
	if section.ParentSectionID != nil {
		parentPath := buildSectionHierarchy(*section.ParentSectionID, sectionMap)
		path = append(path, parentPath...)
	}

	// Add current section name
	path = append(path, pdf.SanitizeFilename(section.Name))

	return path
}

func printUsage() {
	fmt.Println(`Zendesk Content PDF Exporter

Usage:
  zendesk-pdf [OPTIONS]

Required:
  --domain     Zendesk domain (without .zendesk.com)
  --email      User email address
  --token      API token

Optional:
  --output-dir     Output directory (default: ./output)
  --section-id     Download only articles from specific section
  --article-id     Download only specific article
  --parallel       Number of parallel workers (default: 5)
  --format         Output format: pdf, html, markdown (default: pdf)
  --verbose        Enable verbose logging
  --help           Show this help message

Environment Variables:
  ZENDESK_DOMAIN   Zendesk domain
  ZENDESK_EMAIL    User email address
  ZENDESK_TOKEN    API token

Examples:
  # Export all articles
  zendesk-pdf --domain=company --email=user@example.com --token=your_token

  # Export specific section
  zendesk-pdf --domain=company --section-id=12345 --email=user@example.com --token=your_token

  # Export single article
  zendesk-pdf --domain=company --article-id=67890 --email=user@example.com --token=your_token`)
}
