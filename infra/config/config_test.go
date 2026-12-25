package config

import (
	"testing"
	"time"
)

func validConfig() *Config {
	return &Config{
		Server: Server{Port: 8080},
		CORS:   CORS{AllowedOrigins: []string{"*"}},
		Mongo:  Mongo{URI: "mongodb://localhost:27017/bajkom"},
		Storage: Storage{
			Driver:   StorageDriverLocal,
			LocalDir: "./storage",
		},
		Weather: Weather{
			OpenMeteoBaseURL: "https://api.open-meteo.com/v1/forecast",
			Timeout:          time.Second,
			Zone:             "Europe/Sarajevo",
		},
		Keycloak: Keycloak{
			URL:      "http://localhost:8080",
			Realm:    "bajkom",
			ClientID: "bajkom-api",
			Issuer:   "http://localhost:8080/realms/bajkom",
		},
		Observability: Observability{MetricsEnabled: true, MetricsPath: "/metrics"},
	}
}

func TestValidateAcceptsDefaults(t *testing.T) {
	if err := validConfig().Validate(); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}
}

func TestValidateRejectsBadValues(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Config)
	}{
		{"bad port", func(c *Config) { c.Server.Port = 0 }},
		{"missing mongo", func(c *Config) { c.Mongo.URI = "" }},
		{"bad storage driver", func(c *Config) { c.Storage.Driver = "ftp" }},
		{"s3 missing bucket", func(c *Config) { c.Storage.Driver = StorageDriverS3; c.Storage.S3.Endpoint = "http://x" }},
		{"bad weather zone", func(c *Config) { c.Weather.Zone = "Not/AZone" }},
		{"missing keycloak realm", func(c *Config) { c.Keycloak.Realm = "" }},
		{"fcm missing project", func(c *Config) { c.Notifications.FCMEnabled = true }},
		{"negative radius", func(c *Config) { c.Notifications.NearbyNotifyRadiusKm = -1 }},
		{"bad metrics path", func(c *Config) { c.Observability.MetricsPath = "metrics" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validConfig()
			tc.mutate(cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("expected validation error for %s", tc.name)
			}
		})
	}
}
