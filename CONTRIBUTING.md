# Contributing to Zendesk Content PDF Exporter

Thank you for your interest in contributing to this project! We welcome contributions from the community.

## Development Setup

### Prerequisites

- Go 1.24 or later
- Google Chrome (for PDF conversion)
- Make
- Git

### Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/your-username/get-zendesk-content.git
   cd get-zendesk-content
   ```

3. Install dependencies:
   ```bash
   make deps
   ```

4. Run the development checks:
   ```bash
   make dev
   ```

## Development Workflow

### Code Style

- Follow standard Go conventions (`gofmt`, `goimports`)
- Use meaningful variable and function names
- Add comments for exported functions and complex logic
- Keep functions small and focused

### Testing

- Write tests for new functionality
- Ensure all tests pass: `make test`
- Maintain or improve test coverage
- Run the full test suite before submitting PRs

### Quality Checks

Before submitting a pull request, run:

```bash
make ci
```

This runs:
- Code formatting (`make fmt`)
- Linting (`make lint`)
- Tests with coverage (`make test`)
- Security checks (`make sec`)
- Build verification (`make build`)

## Submitting Changes

### Pull Request Process

1. Create a feature branch from `main`:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. Make your changes with clear, focused commits
3. Write descriptive commit messages
4. Push to your fork and submit a pull request

### Pull Request Guidelines

- Provide a clear description of the problem and solution
- Reference any related issues
- Include tests for new functionality
- Update documentation if needed
- Ensure all CI checks pass

### Commit Message Format

Use clear, descriptive commit messages:

```
feat: add support for custom PDF page sizes
fix: resolve TLS handshake errors with custom domains
docs: update API token configuration guide
test: add tests for section hierarchy building
```

## Types of Contributions

### Bug Reports

When filing a bug report, please include:

- Go version (`go version`)
- Operating system and version
- Steps to reproduce the issue
- Expected vs actual behavior
- Relevant log output or error messages

### Feature Requests

For feature requests, please describe:

- The problem you're trying to solve
- Your proposed solution
- Any alternatives you've considered
- Whether you're willing to implement it

### Code Contributions

We welcome:

- Bug fixes
- New features
- Performance improvements
- Documentation improvements
- Test coverage improvements

## Code Review Process

1. All submissions require review before merging
2. Reviewers will check for:
   - Code quality and style
   - Test coverage
   - Documentation updates
   - Breaking changes
3. Address review feedback promptly
4. Maintainers will merge approved PRs

## Release Process

Releases are managed by project maintainers:

1. Version bumps follow semantic versioning
2. Release notes are generated from changelog
3. Binaries are built automatically via CI
4. Distribution includes multiple platforms

## Getting Help

- Check existing issues for similar problems
- Review the README.md and documentation
- Ask questions in issue discussions
- Reach out to maintainers if needed

## Code of Conduct

This project follows standard open source community guidelines:

- Be respectful and inclusive
- Focus on constructive feedback
- Help newcomers get started
- Maintain a welcoming environment

Thank you for contributing!