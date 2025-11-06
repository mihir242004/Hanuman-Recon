package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Scanner   ScannerConfig   `mapstructure:"scanner"`
	Export    ExportConfig    `mapstructure:"export"`
	Logging   LoggingConfig   `mapstructure:"logging"`
}

// ServerConfig holds web server configuration
type ServerConfig struct {
	Host      string `mapstructure:"host"`
	Port      int    `mapstructure:"port"`
	EnableCORS bool   `mapstructure:"enable_cors"`
	Debug     bool   `mapstructure:"debug"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Path           string `mapstructure:"path"`
	MaxConnections int    `mapstructure:"max_connections"`
}

// ScannerConfig holds scanner-related configuration
type ScannerConfig struct {
	ConcurrentScans int              `mapstructure:"concurrent_scans"`
	TimeoutNetwork  string           `mapstructure:"timeout_network"`
	TimeoutWeb      string           `mapstructure:"timeout_web"`
	TimeoutDomain   string           `mapstructure:"timeout_domain"`
	Network         NetworkConfig    `mapstructure:"network"`
	Web             WebConfig        `mapstructure:"web"`
	Domain          DomainConfig     `mapstructure:"domain"`
}

// NetworkConfig holds network scanner configuration
type NetworkConfig struct {
	MaxPorts    []int  `mapstructure:"max_ports"`
	DefaultPorts []int `mapstructure:"default_ports"`
	ScanTechniques []string `mapstructure:"scan_techniques"`
}

// WebConfig holds web scanner configuration
type WebConfig struct {
	UserAgents   []string `mapstructure:"user_agents"`
	MaxRedirects int      `mapstructure:"max_redirects"`
	VerifySSL    bool     `mapstructure:"verify_ssl"`
}

// DomainConfig holds domain intelligence configuration
type DomainConfig struct {
	DNSServers      []string `mapstructure:"dns_servers"`
	WhoisTimeout    string   `mapstructure:"whois_timeout"`
	SubdomainWordlist string `mapstructure:"subdomain_wordlist"`
}

// ExportConfig holds export configuration
type ExportConfig struct {
	OutputDirectory string `mapstructure:"output_directory"`
	MaxFileSize     string `mapstructure:"max_file_size"`
}

// LoggingConfig holds logging configuration
type LoggingConfig struct {
	Level      string `mapstructure:"level"`
	File       string `mapstructure:"file"`
	MaxSize    string `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
}

// LoadConfig loads configuration from file and environment variables
func LoadConfig() (*Config, error) {
	// Set default configuration directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("could not get user home directory: %w", err)
	}

	configDir := filepath.Join(homeDir, ".hanuman-recon")
	configPath := filepath.Join(configDir, "config.yaml")

	// Check for custom config path from environment
	if customPath := os.Getenv("HANUMAN_CONFIG_PATH"); customPath != "" {
		configPath = customPath
	}

	// Create config directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("could not create config directory: %w", err)
	}

	// Set up viper
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configDir)
	viper.AddConfigPath("./configs") // Also check local configs directory

	// Set environment variable prefix
	viper.SetEnvPrefix("HANUMAN")
	viper.AutomaticEnv()

	// Set default values
	setDefaults()

	// Try to read config file, but don't fail if it doesn't exist
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found, create default config
			if err := createDefaultConfig(configPath); err != nil {
				return nil, fmt.Errorf("could not create default config: %w", err)
			}
		} else {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	// Unmarshal config
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("could not unmarshal config: %w", err)
	}

	// Expand paths that use ~
	if config.Database.Path[:2] == "~/" {
		config.Database.Path = filepath.Join(homeDir, config.Database.Path[2:])
	}

	if config.Logging.File[:2] == "~/" {
		config.Logging.File = filepath.Join(homeDir, config.Logging.File[2:])
	}

	if config.Export.OutputDirectory[:2] == "~/" {
		config.Export.OutputDirectory = filepath.Join(homeDir, config.Export.OutputDirectory[2:])
	}

	if config.Domain.SubdomainWordlist[:2] == "~/" {
		config.Domain.SubdomainWordlist = filepath.Join(homeDir, config.Domain.SubdomainWordlist[2:])
	}

	return &config, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.host", "127.0.0.1")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.enable_cors", true)
	viper.SetDefault("server.debug", false)

	// Database defaults
	viper.SetDefault("database.path", "~/.hanuman-recon/database.db")
	viper.SetDefault("database.max_connections", 10)

	// Scanner defaults
	viper.SetDefault("scanner.concurrent_scans", 3)
	viper.SetDefault("scanner.timeout_network", "30s")
	viper.SetDefault("scanner.timeout_web", "60s")
	viper.SetDefault("scanner.timeout_domain", "30s")

	// Network scanning defaults
	viper.SetDefault("scanner.network.default_ports", []int{22, 23, 53, 80, 135, 139, 443, 445, 993, 995, 1723, 3306, 3389, 5432, 5900})
	viper.SetDefault("scanner.network.scan_techniques", []string{"syn", "connect", "udp"})

	// Web scanning defaults
	viper.SetDefault("scanner.web.user_agents", []string{"Hanuman-Recon/1.0", "Mozilla/5.0 (compatible; ReconBot)"})
	viper.SetDefault("scanner.web.max_redirects", 5)
	viper.SetDefault("scanner.web.verify_ssl", false)

	// Domain intelligence defaults
	viper.SetDefault("scanner.domain.dns_servers", []string{"8.8.8.8", "1.1.1.1"})
	viper.SetDefault("scanner.domain.whois_timeout", "10s")
	viper.SetDefault("scanner.domain.subdomain_wordlist", "~/.hanuman-recon/wordlists/subdomains.txt")

	// Export defaults
	viper.SetDefault("export.output_directory", "~/.hanuman-recon/exports")
	viper.SetDefault("export.max_file_size", "100MB")

	// Logging defaults
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.file", "~/.hanuman-recon/logs/hanuman.log")
	viper.SetDefault("logging.max_size", "50MB")
	viper.SetDefault("logging.max_backups", 5)
}

// createDefaultConfig creates a default configuration file
func createDefaultConfig(path string) error {
	// Create the directories for the config file
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	// Default configuration as YAML string
	defaultConfig := `# Server Configuration
server:
  host: "127.0.0.1"
  port: 8080
  enable_cors: true
  debug: false

# Database Configuration
database:
  path: "~/.hanuman-recon/database.db"
  max_connections: 10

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

# Logging Configuration
logging:
  level: "info"
  file: "~/.hanuman-recon/logs/hanuman.log"
  max_size: "50MB"
  max_backups: 5
`

	return os.WriteFile(path, []byte(defaultConfig), 0644)
}

// GetConfigDir returns the configuration directory path
func GetConfigDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(homeDir, ".hanuman-recon")

	// Create directory if it doesn't exist
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return "", err
	}

	return configDir, nil
}