package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"slices"
	"strconv"

	"github.com/joho/godotenv"
)

const (
	AppEnvProduction  = "production"
	AppEnvDevelopment = "development"
)

type Config struct {
	AppEnv         AppEnvConfig
	ServerConfig   ServerConfig
	DatabaseConfig DatabaseConfig
}

func (c *Config) Validate() error {
	if !slices.Contains([]string{AppEnvProduction, AppEnvDevelopment}, c.AppEnv.Value) {
		return fmt.Errorf("invalid APP_ENV: '%s'", c.AppEnv.Value)
	}

	if ip := net.ParseIP(c.ServerConfig.Host); ip == nil {
		return fmt.Errorf("invalid SERVER_HOST: '%s'", c.ServerConfig.Host)
	}

	if p, err := strconv.Atoi(c.ServerConfig.Port); err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("invalid SERVER_PORT: '%s'", c.ServerConfig.Port)
	}

	dbAddr, err := url.Parse(c.DatabaseConfig.Address)
	if err != nil || (dbAddr.Scheme != "mongodb" && dbAddr.Scheme != "mongodb+srv") || dbAddr.Host == "" {
		return fmt.Errorf("invalid MONGODB_ADDRESS: '%s'", c.DatabaseConfig.Address)
	}

	return nil
}

type AppEnvConfig struct {
	Value string
}

func (a *AppEnvConfig) IsProduction() bool  { return a.Value == AppEnvProduction }
func (a *AppEnvConfig) IsDevelopment() bool { return a.Value == AppEnvDevelopment }

type ServerConfig struct {
	Host string
	Port string
}

type DatabaseConfig struct {
	Address string
}

func Load() *Config {
	err := godotenv.Overload("../.env")
	if err != nil {
		fmt.Println("failed to load .env file: %w", err)
	}

	c := &Config{
		AppEnv: AppEnvConfig{
			Value: getEnv("BAJKOM_APP", AppEnvProduction),
		},
		ServerConfig: ServerConfig{
			Host: getEnv("BAJKOM_SERVER_HOST", "127.0.0.1"),
			Port: getEnv("BAJKOM_SERVER_PORT", "8080"),
		},
		DatabaseConfig: DatabaseConfig{
			Address: getEnv("BAJKOM_MONGODB_ADDRESS", "mongodb://bajkom:bajkom@localhost:27017/bajkom?authSource=admin"),
		},
	}

	if err := c.Validate(); err != nil {
		panic(err)
	}

	return c
}

func getEnv(k, d string) string {
	if value, exists := os.LookupEnv(k); exists {
		return value
	}

	return d
}
