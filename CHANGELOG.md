# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Planned Features
- Domain intelligence module (WHOIS, DNS enumeration)
- Web UI dashboard and templates
- CLI interface with Cobra
- Advanced export formats (CSV, XML, PDF)
- Screenshot capture functionality
- SSL/TLS certificate analysis
- Advanced web vulnerability scanning

## [1.0.0] - 2024-11-06

### Added
- **Core Architecture**: Complete modular scanner architecture with Go
- **Network Scanning**:
  - Host discovery using multiple techniques
  - Comprehensive port scanning (TCP connect)
  - Service detection and banner grabbing
  - Configurable scan profiles
- **Web Reconnaissance**:
  - DNS brute force subdomain enumeration
  - Technology stack detection from headers and HTML
  - Cookie-based technology identification
  - Certificate transparency integration (placeholder)
- **Database & Storage**:
  - SQLite database with full schema
  - Persistent scan storage with metadata
  - Advanced filtering and search capabilities
  - Result comparison and change detection
- **Real-time Features**:
  - WebSocket support for live scan progress
  - Background job processing
  - Concurrent scan management
  - Real-time result streaming
- **API Framework**:
  - RESTful API with full CRUD operations
  - Comprehensive scan management endpoints
  - WebSocket events for real-time updates
  - JSON result export functionality
- **Configuration Management**:
  - YAML-based configuration with Viper
  - Environment variable support
  - Default configuration generation
  - Hot reload support
- **Security Features**:
  - Input validation and sanitization
  - Rate limiting capabilities
  - Safe handling of untrusted network data
  - Audit logging of all scan activities
- **Build System**:
  - Comprehensive Makefile with development tools
  - Multi-platform release builds
  - Docker containerization support
  - Development mode with hot reload

### Security
- Local-first data storage (no external telemetry)
- Optional data encryption for sensitive results
- Safe execution with no code from scan results
- Comprehensive input validation
- Secure temporary file handling

### Documentation
- Complete README with installation and usage
- API documentation with examples
- Security policy and responsible disclosure
- Contributing guidelines and code of conduct
- Architecture documentation

### Infrastructure
- GitHub Actions CI/CD pipeline
- Issue and pull request templates
- Comprehensive testing framework
- Code quality tools and linting
- Multi-platform binary distribution

## [0.9.0] - Development Phase

### Added
- Initial project structure and Go module setup
- Basic configuration management system
- Database schema design and models
- REST API framework with Gin
- WebSocket infrastructure
- Basic scanner interfaces

### Changed
- Migrated from monolithic to modular architecture
- Improved error handling throughout codebase
- Enhanced logging and debugging capabilities

## [0.1.0] - 2024-10-XX

### Added
- Project initialization
- Basic repository structure
- Initial README and documentation

---

## Version History

### Version Numbering Scheme

- **MAJOR** (X.0.0): Breaking changes, major feature releases
- **MINOR** (X.Y.0): New features, improvements (backward compatible)
- **PATCH** (X.Y.Z): Bug fixes, security patches (backward compatible)

### Release Cadence

- **Major releases**: Every 6-12 months
- **Minor releases**: Every 1-3 months
- **Patch releases**: As needed for security and critical bugs

### Support Policy

- **Current version**: Full support including new features
- **Previous major version**: Security patches only
- **Older versions**: No longer supported

### Security Updates

- **Critical vulnerabilities**: Patched within 7 days
- **High severity**: Patched within 14 days
- **Medium severity**: Patched within 30 days
- **Low severity**: Patched in next release cycle

### Deprecation Policy

- **Features**: Deprecated at least one major version before removal
- **APIs**: Deprecated with clear migration path
- **Configuration**: Maintained backward compatibility when possible

---

## Contributing to Changelog

When contributing to Hanuman-Recon, please:

1. **Add entries** to the "Unreleased" section
2. **Follow the format** (Added, Changed, Deprecated, Removed, Fixed, Security)
3. **Include issue numbers** where applicable
4. **Be descriptive** but concise
5. **Group related changes** together

### Example Entry

```markdown
### Added
- Port scanning timeout configuration (#123)
- WebSocket reconnection logic (#124)

### Fixed
- Memory leak in scanner workers (#125)
- Database connection pool exhaustion (#126)
```

For more details, see the [Contributing Guidelines](CONTRIBUTING.md).