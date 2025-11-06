# Contributing to Hanuman-Recon

Thank you for your interest in contributing to Hanuman-Recon! This document provides guidelines and information for contributors.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Workflow](#development-workflow)
- [Pull Request Process](#pull-request-process)
- [Coding Standards](#coding-standards)
- [Testing](#testing)
- [Documentation](#documentation)
- [Security](#security)
- [Release Process](#release-process)

## Code of Conduct

This project adheres to the [Code of Conduct](CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code.

## Getting Started

### Prerequisites

- Go 1.21 or later
- Git
- Make (for build automation)
- Docker (optional, for containerized development)

### Setup Development Environment

1. **Fork the repository**
   ```bash
   # Fork the repository on GitHub, then clone your fork
   git clone https://github.com/YOUR_USERNAME/Hanuman-Recon.git
   cd Hanuman-Recon
   ```

2. **Add upstream remote**
   ```bash
   git remote add upstream https://github.com/hanuman-recon/hanuman-recon.git
   ```

3. **Install dependencies**
   ```bash
   make setup-dev
   ```

4. **Verify setup**
   ```bash
   make check
   ```

### Development Commands

```bash
# Build the application
make build

# Run tests
make test

# Run tests with coverage
make test-coverage

# Run linter
make lint

# Format code
make format

# Run development server with hot reload
make dev
```

## Development Workflow

1. **Create an issue** (if one doesn't exist) describing the feature or bug fix
2. **Create a feature branch** from the `main` branch
   ```bash
   git checkout -b feature/your-feature-name
   ```
3. **Make your changes** following the coding standards
4. **Test your changes** thoroughly
5. **Commit your changes** with descriptive messages
6. **Push to your fork** and create a pull request

### Branch Naming

Use descriptive branch names:
- `feature/feature-name` for new features
- `bugfix/bug-description` for bug fixes
- `docs/documentation-update` for documentation changes
- `refactor/code-improvement` for refactoring

### Commit Messages

Follow the [Conventional Commits](https://www.conventionalcommits.org/) specification:

```
type(scope): description

[optional body]

[optional footer]
```

Types:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code formatting changes
- `refactor`: Code refactoring
- `test`: Test additions or changes
- `chore`: Maintenance tasks

Examples:
```
feat(scanner): add UDP port scanning support

Implements UDP port scanning with configurable timeout and
concurrent scanning capabilities. Closes #123.

Co-authored-by: Jane Doe <jane@example.com>
```

```
fix(api): resolve WebSocket connection leak

Fixed issue where WebSocket connections were not properly
closed during server shutdown, causing memory leaks.
```

## Pull Request Process

### Before Submitting

1. **Test thoroughly**
   ```bash
   make test
   make lint
   ```

2. **Update documentation** if needed
3. **Rebase on main** if your branch has fallen behind
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```

### Pull Request Requirements

- **Clear title** describing the change
- **Detailed description** explaining what was changed and why
- **Related issues** linked (using `Closes #123` or `Fixes #123`)
- **Tests included** for new functionality
- **Documentation updated** if applicable
- **All CI checks passing**

### Pull Request Template

When creating a pull request, use the provided template and fill in:
- **Description** of the change
- **Type of change** (bug fix, new feature, etc.)
- **Testing** performed
- **Checklist** confirming requirements are met

## Coding Standards

### Go Guidelines

Follow [Effective Go](https://golang.org/doc/effective_go.html) and the official Go formatting:

```bash
# Format code
go fmt ./...

# Vet code
go vet ./...
```

### Code Style

- Use **gofmt** for formatting
- Keep **functions small** and focused
- Use **meaningful variable names**
- **Comment public functions** and complex logic
- **Handle errors properly** - don't ignore them
- **Prefer composition over inheritance**

### Security Considerations

- **Validate all inputs**
- **Handle errors gracefully**
- **Use parameterized queries** (when applicable)
- **Never execute untrusted code**
- **Follow secure coding practices**

### Performance

- **Use context.Context** for cancellations
- **Implement proper timeouts**
- **Handle resources correctly** (defer close, etc.)
- **Avoid unnecessary allocations**
- **Use concurrent patterns** where appropriate

## Testing

### Test Coverage

- **Unit tests** for all packages
- **Integration tests** for critical paths
- **End-to-end tests** for user workflows
- Aim for **80%+ coverage**

### Test Structure

```go
func TestFunctionName(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected string
        wantErr  bool
    }{
        {
            name:     "valid input",
            input:    "test",
            expected: "result",
            wantErr:  false,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := FunctionName(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("FunctionName() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if result != tt.expected {
                t.Errorf("FunctionName() = %v, want %v", result, tt.expected)
            }
        })
    }
}
```

### Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific test
go test -v ./internal/scanner/network

# Run tests with race detection
go test -race ./...
```

## Documentation

### Code Documentation

- **Document public functions** with Godoc comments
- **Add examples** for complex functionality
- **Explain algorithms** and design decisions
- **Document configuration options**

### README Updates

- Update **installation instructions** if needed
- Add **usage examples** for new features
- Update **API documentation** for changes
- Keep **changelog** up to date

### API Documentation

- Document **REST API endpoints**
- Provide **example requests/responses**
- Document **WebSocket events**
- Include **error codes** and meanings

## Security

### Vulnerability Disclosure

- **Do NOT open public issues** for security vulnerabilities
- Follow the [Security Policy](SECURITY.md) for disclosure
- Use **private security advisory** for vulnerability reports

### Security Reviews

- All changes undergo **security review**
- Focus on **input validation** and **data handling**
- Consider **threat model implications**
- Ensure **secure defaults**

## Release Process

### Versioning

Follow [Semantic Versioning](https://semver.org/):
- **MAJOR**: Breaking changes
- **MINOR**: New features (backward compatible)
- **PATCH**: Bug fixes (backward compatible)

### Release Checklist

1. **Update version** in all relevant files
2. **Update CHANGELOG.md**
3. **Run full test suite**
4. **Build release binaries**
5. **Create Git tag**
6. **Create GitHub release**
7. **Update documentation**

### Release Commands

```bash
# Build release binaries
make release

# Create Git tag
git tag -a v1.0.0 -m "Release version 1.0.0"
git push origin v1.0.0
```

## Getting Help

- **GitHub Issues**: For bugs and feature requests
- **GitHub Discussions**: For questions and general discussion
- **Security Issues**: security@hanuman-recon.org
- **Code of Conduct**: Conduct violations

## Recognition

Contributors are recognized in:
- **README.md** contributors section
- **Release notes** for significant contributions
- **Git history** with proper attribution

Thank you for contributing to Hanuman-Recon! Your contributions help make this project better for everyone.