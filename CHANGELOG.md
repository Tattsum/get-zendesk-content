# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial release of Zendesk Content PDF Exporter
- Full Zendesk Help Center API integration with authentication
- PDF conversion using headless Chrome (go-rod)
- Hierarchical directory structure based on Zendesk categories and sections
- Cursor-based pagination for complete article retrieval
- Article/section dual entity detection and handling
- Command-line interface with comprehensive options
- Environment variable support for configuration
- Concurrent processing with configurable worker pools
- Progress logging with structured output
- Cross-platform binary builds (Windows, macOS, Linux)
- Comprehensive test coverage with CI/CD integration
- Security-focused development with dependency scanning
- Multi-language linting and formatting (Go, Markdown, YAML)
- Archive creation for output distribution
- TLS configuration for custom domain support

### Technical Features
- Go 1.24 compatibility
- Recursive section hierarchy traversal
- Filename sanitization for cross-platform compatibility
- Custom domain and standard Zendesk subdomain support
- Robust error handling and retry logic
- Memory-efficient processing for large content sets

### Documentation
- Comprehensive README.md with usage examples
- USAGE.md with detailed configuration options
- CONTRIBUTING.md for development guidelines
- SECURITY.md for vulnerability reporting and best practices
- MIT License for open source distribution

### Development Tools
- Makefile with comprehensive build, test, and quality targets
- GitHub Actions CI/CD workflows
- golangci-lint configuration
- Code coverage reporting
- Automated security scanning
- Multi-format archive creation

## [1.0.0] - 2025-01-19

### Added
- Initial public release

---

## Release Notes

### Version 1.0.0

This is the initial public release of the Zendesk Content PDF Exporter. The tool provides a complete solution for extracting and converting Zendesk Help Center content to PDF format for use with NotebookLM and other document analysis tools.

**Key Features:**
- Complete Zendesk Help Center content extraction
- High-quality PDF conversion with headless Chrome
- Intelligent directory organization matching Zendesk structure
- Support for both standard and custom Zendesk domains
- Robust pagination handling for large content sets
- Cross-platform compatibility

**Getting Started:**
1. Download the appropriate binary for your platform
2. Configure your Zendesk API credentials
3. Run the tool to extract and convert your content
4. Use the generated PDFs with NotebookLM or other tools

See README.md for detailed installation and usage instructions.

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines and how to contribute to this project.

## Security

See [SECURITY.md](SECURITY.md) for security policy and vulnerability reporting.