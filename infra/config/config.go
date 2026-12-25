package config

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Server struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

func (s Server) Address() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

type CORS struct {
	AllowedOrigins []string
}

type Mongo struct {
	URI            string
	Database       string
	ConnectTimeout time.Duration
}

type S3 struct {
	Endpoint        string
	AccessKey       string
	SecretKey       string
	Bucket          string
	Region          string
	PathStyleAccess bool
	PublicURL       string
}

type Storage struct {
	Driver   string
	LocalDir string
	S3       S3
}

type Weather struct {
	OpenMeteoBaseURL string
	Timeout          time.Duration
	Zone             string
}

type Notifications struct {
	FCMEnabled           bool
	FCMProjectID         string
	FCMCredentialsFile   string
	NearbyNotifyRadiusKm float64
}

type Log struct {
	Level  string
	Format string
}

type Keycloak struct {
	URL          string
	Realm        string
	ClientID     string
	ClientSecret string
	Issuer       string
}

type Observability struct {
	MetricsEnabled bool
	MetricsPath    string
}

type Search struct {
	EmbeddingsEnabled bool
}

type Config struct {
	Server        Server
	CORS          CORS
	Mongo         Mongo
	Storage       Storage
	Weather       Weather
	Notifications Notifications
	Log           Log
	Keycloak      Keycloak
	Observability Observability
	Search        Search
}

const (
	StorageDriverLocal = "local"
	StorageDriverS3    = "s3"
)

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Server: Server{
			Host:            envString("SERVER_HOST", ""),
			Port:            envInt("SERVER_PORT", 8080),
			ReadTimeout:     envSeconds("SERVER_READ_TIMEOUT_SECONDS", 15*time.Second),
			WriteTimeout:    envSeconds("SERVER_WRITE_TIMEOUT_SECONDS", 30*time.Second),
			ShutdownTimeout: envSeconds("SERVER_SHUTDOWN_TIMEOUT_SECONDS", 10*time.Second),
		},
		CORS: CORS{
			AllowedOrigins: envStringSlice("CORS_ALLOWED_ORIGINS", []string{"*"}),
		},
		Mongo: Mongo{
			URI:            envString("MONGODB_URI", "mongodb://bajkom:bajkom@localhost:27017/bajkom?authSource=admin"),
			Database:       envString("MONGODB_DATABASE", ""),
			ConnectTimeout: envSeconds("MONGODB_CONNECT_TIMEOUT_SECONDS", 10*time.Second),
		},
		Storage: Storage{
			Driver:   envString("STORAGE_DRIVER", StorageDriverLocal),
			LocalDir: envString("STORAGE_LOCAL_DIR", "./storage"),
			S3: S3{
				Endpoint:        envString("S3_ENDPOINT", ""),
				AccessKey:       envString("S3_ACCESS_KEY", ""),
				SecretKey:       envString("S3_SECRET_KEY", ""),
				Bucket:          envString("S3_BUCKET", ""),
				Region:          envString("S3_REGION", "us-east-1"),
				PathStyleAccess: envBool("S3_PATH_STYLE_ACCESS", true),
				PublicURL:       envString("S3_PUBLIC_URL", ""),
			},
		},
		Weather: Weather{
			OpenMeteoBaseURL: envString("OPEN_METEO_BASE_URL", "https://api.open-meteo.com/v1/forecast"),
			Timeout:          envSeconds("OPEN_METEO_TIMEOUT_SECONDS", 10*time.Second),
			Zone:             envString("WEATHER_ZONE", "Europe/Sarajevo"),
		},
		Notifications: Notifications{
			FCMEnabled:           envBool("FCM_ENABLED", false),
			FCMProjectID:         envString("FCM_PROJECT_ID", ""),
			FCMCredentialsFile:   envString("FCM_CREDENTIALS_FILE", ""),
			NearbyNotifyRadiusKm: float64(envInt("NEARBY_NOTIFY_RADIUS_KM", 20)),
		},
		Log: Log{
			Level:  envString("LOG_LEVEL", "info"),
			Format: envString("LOG_FORMAT", "json"),
		},
		Keycloak: Keycloak{
			URL:          envString("KEYCLOAK_URL", "http://localhost:8080"),
			Realm:        envString("KEYCLOAK_REALM", "bajkom"),
			ClientID:     envString("KEYCLOAK_CLIENT_ID", "bajkom-api"),
			ClientSecret: envString("KEYCLOAK_CLIENT_SECRET", ""),
			Issuer:       envString("KEYCLOAK_ISSUER", ""),
		},
		Observability: Observability{
			MetricsEnabled: envBool("METRICS_ENABLED", true),
			MetricsPath:    envString("METRICS_PATH", "/metrics"),
		},
		Search: Search{
			EmbeddingsEnabled: envBool("SEARCH_EMBEDDINGS_ENABLED", false),
		},
	}

	if cfg.Keycloak.Issuer == "" && cfg.Keycloak.URL != "" && cfg.Keycloak.Realm != "" {
		cfg.Keycloak.Issuer = strings.TrimSuffix(cfg.Keycloak.URL, "/") + "/realms/" + cfg.Keycloak.Realm
	}

	return cfg, cfg.Validate()
}

func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config is nil")
	}
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server port %d is out of range", c.Server.Port)
	}
	if err := validateCORS(c.CORS); err != nil {
		return err
	}
	if strings.TrimSpace(c.Mongo.URI) == "" {
		return errors.New("mongodb uri is required")
	}
	if err := validateStorage(c.Storage); err != nil {
		return err
	}
	if err := validateWeather(c.Weather); err != nil {
		return err
	}
	if err := validateNotifications(c.Notifications); err != nil {
		return err
	}
	if err := validateKeycloak(c.Keycloak); err != nil {
		return err
	}
	if c.Observability.MetricsEnabled && !strings.HasPrefix(c.Observability.MetricsPath, "/") {
		return errors.New("metrics path must start with /")
	}
	return nil
}

func validateCORS(c CORS) error {
	for _, origin := range c.AllowedOrigins {
		if strings.TrimSpace(origin) == "" {
			return errors.New("cors allowed origin must not be empty")
		}
	}
	return nil
}

func validateStorage(s Storage) error {
	switch s.Driver {
	case StorageDriverLocal:
		if strings.TrimSpace(s.LocalDir) == "" {
			return errors.New("storage local dir is required for local driver")
		}
		return nil
	case StorageDriverS3:
		if strings.TrimSpace(s.S3.Bucket) == "" {
			return errors.New("s3 bucket is required for s3 driver")
		}
		if strings.TrimSpace(s.S3.Endpoint) == "" {
			return errors.New("s3 endpoint is required for s3 driver")
		}
		return nil
	default:
		return fmt.Errorf("unsupported storage driver %q", s.Driver)
	}
}

func validateWeather(w Weather) error {
	if strings.TrimSpace(w.OpenMeteoBaseURL) == "" {
		return errors.New("open meteo base url is required")
	}
	if w.Timeout <= 0 {
		return errors.New("open meteo timeout must be positive")
	}
	if strings.TrimSpace(w.Zone) == "" {
		return errors.New("weather zone is required")
	}
	if _, err := time.LoadLocation(w.Zone); err != nil {
		return fmt.Errorf("invalid weather zone %q: %w", w.Zone, err)
	}
	return nil
}

func validateNotifications(n Notifications) error {
	if n.NearbyNotifyRadiusKm < 0 {
		return errors.New("nearby notify radius must not be negative")
	}
	if n.FCMEnabled {
		if strings.TrimSpace(n.FCMProjectID) == "" {
			return errors.New("fcm project id is required when fcm is enabled")
		}
		if strings.TrimSpace(n.FCMCredentialsFile) == "" {
			return errors.New("fcm credentials file is required when fcm is enabled")
		}
	}
	return nil
}

func validateKeycloak(k Keycloak) error {
	if strings.TrimSpace(k.URL) == "" {
		return errors.New("keycloak url is required")
	}
	if strings.TrimSpace(k.Realm) == "" {
		return errors.New("keycloak realm is required")
	}
	if strings.TrimSpace(k.ClientID) == "" {
		return errors.New("keycloak client id is required")
	}
	if strings.TrimSpace(k.Issuer) == "" {
		return errors.New("keycloak issuer is required")
	}
	return nil
}
