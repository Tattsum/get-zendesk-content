package pdf

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"

	"github.com/Tattsum/get-zendesk-content/pkg/models"
)

type Converter struct {
	browser *rod.Browser
	tempDir string
}

func NewConverter() (*Converter, error) {
	// Start browser with headless mode
	l := launcher.New().Headless(true).Set("no-sandbox")
	url := l.MustLaunch()
	browser := rod.New().ControlURL(url).MustConnect()

	// Create temporary directory for HTML files
	tempDir, err := os.MkdirTemp("", "zendesk-pdf-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}

	return &Converter{
		browser: browser,
		tempDir: tempDir,
	}, nil
}

func (c *Converter) Close() {
	if c.browser != nil {
		c.browser.MustClose()
	}
	if c.tempDir != "" {
		os.RemoveAll(c.tempDir)
	}
}

func (c *Converter) ConvertToPDF(article models.Article, outputPath string) error {
	// Create a clean HTML document
	html := c.createHTMLDocument(article)

	// Create temporary HTML file
	tempFile := filepath.Join(c.tempDir, fmt.Sprintf("article_%d.html", article.ID))
	if err := os.WriteFile(tempFile, []byte(html), 0644); err != nil {
		return fmt.Errorf("failed to write temp HTML file: %w", err)
	}

	// Create a new page
	page := c.browser.MustPage("file://" + tempFile)
	defer page.MustClose()

	// Wait for page to load
	page.MustWaitLoad()

	// Set PDF options
	paperWidth := 8.27
	paperHeight := 11.69
	marginTop := 0.5
	marginBottom := 0.5
	marginLeft := 0.5
	marginRight := 0.5
	scale := 1.0

	pdfOptions := &proto.PagePrintToPDF{
		PrintBackground:   true,
		PaperWidth:        &paperWidth,
		PaperHeight:       &paperHeight,
		MarginTop:         &marginTop,
		MarginBottom:      &marginBottom,
		MarginLeft:        &marginLeft,
		MarginRight:       &marginRight,
		Scale:             &scale,
		PreferCSSPageSize: false,
	}

	// Generate PDF
	pdf, err := page.PDF(pdfOptions)
	if err != nil {
		return fmt.Errorf("failed to generate PDF: %w", err)
	}

	// Read PDF data from stream
	pdfData, err := io.ReadAll(pdf)
	if err != nil {
		return fmt.Errorf("failed to read PDF data: %w", err)
	}

	// Ensure output directory exists
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write PDF to file
	if err := os.WriteFile(outputPath, pdfData, 0644); err != nil {
		return fmt.Errorf("failed to write PDF file: %w", err)
	}

	return nil
}

func (c *Converter) createHTMLDocument(article models.Article) string {
	// Clean up the article body HTML
	cleanBody := c.cleanHTML(article.Body)

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>%s</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            line-height: 1.6;
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
            color: #333;
        }
        h1 {
            color: #2c3e50;
            border-bottom: 2px solid #3498db;
            padding-bottom: 10px;
            margin-bottom: 30px;
        }
        h2, h3, h4, h5, h6 {
            color: #34495e;
            margin-top: 30px;
            margin-bottom: 15px;
        }
        p {
            margin-bottom: 15px;
        }
        code {
            background-color: #f8f9fa;
            padding: 2px 4px;
            border-radius: 3px;
            font-family: 'Monaco', 'Consolas', 'Courier New', monospace;
        }
        pre {
            background-color: #f8f9fa;
            padding: 15px;
            border-radius: 5px;
            overflow-x: auto;
            border-left: 4px solid #3498db;
        }
        blockquote {
            border-left: 4px solid #bdc3c7;
            margin: 0;
            padding-left: 20px;
            color: #7f8c8d;
        }
        table {
            border-collapse: collapse;
            width: 100%%;
            margin: 20px 0;
        }
        th, td {
            border: 1px solid #ddd;
            padding: 12px;
            text-align: left;
        }
        th {
            background-color: #f2f2f2;
            font-weight: bold;
        }
        img {
            max-width: 100%%;
            height: auto;
            display: block;
            margin: 20px auto;
            border-radius: 5px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        .article-meta {
            background-color: #ecf0f1;
            padding: 15px;
            border-radius: 5px;
            margin-bottom: 30px;
            font-size: 14px;
            color: #7f8c8d;
        }
        .article-meta strong {
            color: #2c3e50;
        }
        ul, ol {
            padding-left: 30px;
        }
        li {
            margin-bottom: 5px;
        }
        a {
            color: #3498db;
            text-decoration: none;
        }
        a:hover {
            text-decoration: underline;
        }
    </style>
</head>
<body>
    <h1>%s</h1>
    <div class="article-meta">
        <strong>Article ID:</strong> %d<br>
        <strong>Created:</strong> %s<br>
        <strong>Updated:</strong> %s<br>
        <strong>Locale:</strong> %s
    </div>
    <div class="article-content">
        %s
    </div>
</body>
</html>`,
		article.Title,
		article.Title,
		article.ID,
		article.CreatedAt.Format("2006-01-02 15:04:05"),
		article.UpdatedAt.Format("2006-01-02 15:04:05"),
		article.Locale,
		cleanBody,
	)

	return html
}

func (c *Converter) cleanHTML(html string) string {
	// Remove potentially problematic script tags
	scriptRe := regexp.MustCompile(`(?i)<script[^>]*>.*?</script>`)
	html = scriptRe.ReplaceAllString(html, "")

	// Remove style attributes that might interfere with our CSS
	styleAttrRe := regexp.MustCompile(`(?i)\s+style\s*=\s*["'][^"']*["']`)
	html = styleAttrRe.ReplaceAllString(html, "")

	// Convert relative URLs to absolute if needed
	// This would need the base URL from the Zendesk instance
	// For now, we'll leave them as-is

	return html
}

func SanitizeFilename(filename string) string {
	// Remove or replace invalid characters for file names
	re := regexp.MustCompile(`[<>:"/\\|?*]`)
	cleaned := re.ReplaceAllString(filename, "_")

	// Trim spaces and limit length
	cleaned = strings.TrimSpace(cleaned)
	if len(cleaned) > 200 {
		cleaned = cleaned[:200]
	}

	// Ensure it's not empty
	if cleaned == "" {
		cleaned = "untitled"
	}

	return cleaned
}
