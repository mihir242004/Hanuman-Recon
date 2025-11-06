# Hanuman-Recon

An all-in-one reconnaissance platform that combines network scanning, web reconnaissance, and domain intelligence capabilities. Designed for security professionals and penetration testers to gather intelligence efficiently during security assessments.

## Features

### Network Reconnaissance
- Host discovery using ICMP, TCP ACK, and ARP techniques
- Comprehensive port scanning (TCP SYN, connect, UDP)
- Service version detection and banner grabbing
- OS detection using TCP/IP fingerprinting
- Custom scan profiles (fast, comprehensive, stealth)

### Web Reconnaissance
- Subdomain enumeration (DNS brute force, certificate transparency)
- Technology stack detection (Wappalyzer integration)
- Web application scanning (directories, files, vulnerabilities)
- Header analysis and security headers assessment
- SSL/TLS certificate analysis

### Domain Intelligence
- DNS record enumeration (A, AAAA, MX, NS, TXT, SRV)
- Reverse DNS lookups
- WHOIS information gathering
- Email harvesting and validation
- Social media account discovery

### Dual Interface
- **Web Dashboard**: Modern, responsive web interface with real-time updates
- **CLI Tool**: Powerful command-line interface for automation and scripting

### Real-time Updates
- WebSocket-based live progress tracking
- Real-time result streaming
- Background job processing
- Concurrent scan management

## Quick Start

### Prerequisites

- Go 1.21 or later
- SQLite 3

### Installation

#### Option 1: Build from Source

```bash
# Clone the repository
git clone https://github.com/mihir242004/Hanuman-Recon.git
cd Hanuman-Recon

# Build the application
make build

# Run the web server
make run-server

# Or use the CLI
make run-cli
```

#### Option 2: Install System-wide

```bash
make install
```

This installs the binaries to `/usr/local/bin/`:
- `hanuman-server` - Web server
- `hanuman` - CLI tool

#### Option 3: Docker

```bash
# Build the Docker image
make docker-build

# Run in Docker
make docker-run
```

### First Run

1. **Start the Web Server**
   ```bash
   ./hanuman-server
   ```
   This will:
   - Create `~/.hanuman-recon/` directory structure
   - Initialize SQLite database
   - Generate default configuration file
   - Start the web interface on `http://localhost:8080`

2. **Access the Web Interface**
   Open your browser and navigate to `http://localhost:8080`

3. **Use the CLI**
   ```bash
   # Show help
   ./hanuman --help

   # Start a network scan
   ./hanuman network scan 192.168.1.0/24 --profile fast

   # Start web reconnaissance
   ./hanuman web recon example.com --include-subdomains

   # Start domain intelligence
   ./hanuman domain intel target.org --deep-scan
   ```

## Usage Examples

### Web Interface

1. **Dashboard**: View recent scans, system statistics, and quick actions
2. **Scans**: Start new scans and monitor real-time progress
3. **Results**: Browse, filter, and export scan results
4. **Settings**: Configure scanning options and system settings

### CLI Commands

```bash
# Network Scanning
hanuman network scan 192.168.1.1 --ports 22,80,443 --technique syn
hanuman network scan example.com --host-discovery --service-detection

# Web Reconnaissance
hanuman web recon example.com --subdomains --tech-detection
hanuman web scan https://target.com --directory-scan --ssl-analysis

# Domain Intelligence
hanuman domain intel example.com --dns-enum --whois --email-harvest
hanuman domain scan target.org --deep-scan --social-discovery

# Results Management
hanuman results list --type network --limit 10
hanuman results search "port 22" --format json
hanuman export scan-123 --format csv --output results.csv
```

## Configuration

### Default Configuration File

Configuration is stored in `~/.hanuman-recon/config.yaml`:

```yaml
# Server Configuration
server:
  host: "127.0.0.1"
  port: 8080
  enable_cors: true
  debug: false

# Scanner Configuration
scanner:
  concurrent_scans: 3
  timeout_network: 30s
  timeout_web: 60s
  timeout_domain: 30s

  # Network Scanning
  network:
    default_ports: [22, 23, 53, 80, 135, 139, 443, 445, 993, 995, 1723, 3306, 3389, 5432, 5900]
    scan_techniques: ["syn", "connect", "udp"]

  # Web Scanning
  web:
    user_agents: ["Hanuman-Recon/1.0", "Mozilla/5.0 (compatible; ReconBot)"]
    max_redirects: 5
    verify_ssl: false

  # Domain Intelligence
  domain:
    dns_servers: ["8.8.8.8", "1.1.1.1"]
    whois_timeout: 10s
    subdomain_wordlist: "~/.hanuman-recon/wordlists/subdomains.txt"

# Export Configuration
export:
  output_directory: "~/.hanuman-recon/exports"
  max_file_size: "100MB"
```

### Environment Variables

- `HANUMAN_CONFIG_PATH` - Override config file location
- `HANUMAN_LOG_LEVEL` - Override log level (debug, info, warn, error)
- `HANUMAN_DB_PATH` - Override database location
- `HANUMAN_NO_UI` - Disable web interface (CLI only mode)

## API Reference

### REST API

#### Scans
- `POST /api/v1/scans` - Start new scan
- `GET /api/v1/scans` - List scans
- `GET /api/v1/scans/{id}` - Get scan details
- `PUT /api/v1/scans/{id}` - Update scan
- `DELETE /api/v1/scans/{id}` - Delete scan
- `GET /api/v1/scans/{id}/results` - Get scan results
- `GET /api/v1/scans/{id}/export` - Export results

#### WebSocket
- `GET /ws` - WebSocket endpoint for real-time updates

### WebSocket Events

- `scan.started` - Scan has begun
- `scan.progress` - Progress update
- `scan.completed` - Scan finished
- `scan.error` - Scan failed
- `scan.result` - New result available

## Development

### Setup Development Environment

```bash
# Clone the repository
git clone https://github.com/your-org/Hanuman-Recon.git
cd Hanuman-Recon

# Setup development dependencies
make setup-dev

# Run in development mode with hot reload
make dev
```

### Project Structure

```
Hanuman-Recon/
├── cmd/                    # Application entry points
│   ├── hanuman/           # CLI application
│   └── server/            # Web server
├── internal/              # Internal packages
│   ├── api/              # REST API handlers
│   ├── scanner/          # Core scanning modules
│   │   ├── network/      # Network scanning
│   │   ├── web/          # Web reconnaissance
│   │   └── domain/       # Domain intelligence
│   ├── database/         # Database operations
│   ├── config/           # Configuration management
│   └── websocket/        # WebSocket handlers
├── web/                  # Web UI static files
├── configs/              # Default configurations
├── docs/                 # Documentation
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### Build Commands

```bash
make build          # Build the application
make test           # Run tests
make lint           # Run linter
make format         # Format code
make release        # Build release binaries
make docker-build   # Build Docker image
```

## Security Considerations

### Defensive Use Only

Hanuman-Recon is designed for authorized security testing only. Users must:

- Only scan systems they own or have explicit permission to test
- Comply with all applicable laws and regulations
- Use responsibly and ethically

### Privacy Protection

- All data stored locally by default
- No telemetry or data transmission to external services
- Optional data encryption for sensitive results
- Configurable data retention policies

### Safe Scanning

- Input validation and sanitization
- Rate limiting to prevent abuse
- Safe handling of untrusted network data
- No execution of code from scan results

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

- **Documentation**: [docs/](docs/)
- **Issues**: [GitHub Issues](https://github.com/your-org/Hanuman-Recon/issues)
- **Discussions**: [GitHub Discussions](https://github.com/your-org/Hanuman-Recon/discussions)

## Acknowledgments

- Built with Go for performance and concurrency
- Inspired by industry-standard reconnaissance tools
- Security-focused design for responsible disclosure
