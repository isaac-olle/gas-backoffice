package config

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Environment string            `yaml:"environment"`
	Server      ServerConfig      `yaml:"server"`
	UserManager UserManagerConfig `yaml:"user_manager"`
	Backoffice  BackofficeConfig  `yaml:"backoffice"`
	Protocol    URLConfig         `yaml:"protocol"`
	Security    SecurityConfig    `yaml:"security"`
	Audit       AuditConfig       `yaml:"audit"`
	Databases   DatabasesConfig   `yaml:"databases"`
}

type URLConfig struct {
	URL string `yaml:"url"`
}

type SecurityConfig struct {
	// EncryptionKey is a base64-encoded 32-byte key (AES-256) used to encrypt
	// secrets at rest (e.g. identity provider client secrets).
	URL                     string `yaml:"url"`
	EncryptionKey           string `yaml:"encryption_key"`
	ClientAssertionAudience string `yaml:"client_assertion_audience"`
}

type ServerConfig struct {
	Port                   string   `yaml:"port"`
	ShutdownTimeoutSeconds int      `yaml:"shutdown_timeout"`
	AllowedOrigins         []string `yaml:"allowed_origins"`
	// CookieOrigins are the origins (the backoffice frontend) whose requests
	// are authenticated with the access token cookie instead of a Bearer token.
	CookieOrigins []string `yaml:"cookie_origins"`
}

func (s ServerConfig) ShutdownTimeout() time.Duration {
	return time.Duration(s.ShutdownTimeoutSeconds) * time.Second
}

func (s *ServerConfig) UnmarshalYAML(value *yaml.Node) error {
	var raw struct {
		Port                   string `yaml:"port"`
		ShutdownTimeoutSeconds int    `yaml:"shutdown_timeout"`
		AllowedOrigins         string `yaml:"allowed_origins"`
		CookieOrigins          string `yaml:"cookie_origins"`
	}
	if err := value.Decode(&raw); err != nil {
		return err
	}
	s.Port = raw.Port
	s.ShutdownTimeoutSeconds = raw.ShutdownTimeoutSeconds
	s.AllowedOrigins = splitOrigins(raw.AllowedOrigins)
	s.CookieOrigins = splitOrigins(raw.CookieOrigins)
	return nil
}

func splitOrigins(raw string) []string {
	var origins []string
	for _, o := range strings.Split(raw, ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}
	return origins
}

type UserManagerConfig struct {
	URL                         string `yaml:"url"`
	Name                        string `yaml:"name"`
	SeedToken                   string `yaml:"seed_token"`
	BackofficeClientId          string `yaml:"backoffice_client_id"`
	BackofficeClientRedirectUri string `yaml:"backoffice_client_redirect_uri"`
	BackofficeClientSecret      string `yaml:"backoffice_client_secret"`
}

type BackofficeConfig struct {
	URL                 string `yaml:"url"`
	ProtectedResourceId string `yaml:"protected_resource_id"`
	// GasSubscriptionId is the subscription whose clients may call backoffice.
	GasSubscriptionId string `yaml:"gas_subscription_id"`
}

type AuditConfig struct {
	URL                 string `yaml:"url"`
	ProtectedResourceId string `yaml:"protected_resource_id"`
}

type DatabasesConfig struct {
	Postgres      string `yaml:"postgres"`
	MigrationsDSN string `yaml:"migrations_dsn"`
}

func Load() (*Config, error) {
	env := EnvOr("ENV", "local")
	if env == "local" {
		_ = godotenv.Load(".env.local") // Local environment file is optional.
	}

	configPath := EnvOr("CONFIG_FILE_PATH", "config/config.yaml")

	raw, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("error reading %s: %w", configPath, err)
	}

	expanded := os.ExpandEnv(string(raw))

	cfg := &Config{}
	if err = yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return nil, fmt.Errorf("error parsing config.yaml: %w", err)
	}

	cfg.Security.ClientAssertionAudience = strings.TrimSpace(cfg.Security.ClientAssertionAudience)
	if cfg.Security.ClientAssertionAudience == "" && cfg.Protocol.URL != "" {
		cfg.Security.ClientAssertionAudience = strings.TrimRight(cfg.Protocol.URL, "/") + "/v1/oauth2/token"
	}

	if err = cfg.validateAuthentication(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// validateAuthentication reports missing values that bearer authentication cannot start without:
// each context validates its own URL as the token audience (ADR-022, ADR-024).
func (c *Config) validateAuthentication() error {
	required := map[string]string{
		"user_manager.url":                  c.UserManager.URL,
		"user_manager.backoffice_client_id": c.UserManager.BackofficeClientId,
		"backoffice.url":                    c.Backoffice.URL,
		"backoffice.protected_resource_id":  c.Backoffice.ProtectedResourceId,
		"backoffice.gas_subscription_id":    c.Backoffice.GasSubscriptionId,
		"audit.url":                         c.Audit.URL,
		"audit.protected_resource_id":       c.Audit.ProtectedResourceId,
	}
	var missing []string
	for name, value := range required {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("missing configuration: %s", strings.Join(missing, ", "))
	}
	return nil
}
