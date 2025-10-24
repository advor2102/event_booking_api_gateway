package config

import (
	"os"
)

type Config struct {
	Port              string
	AuthServiceURL    string
	ProductServiceURL string
}

func Load() *Config {
	return &Config{
		Port:              getEnv("PORT", ":8888"),
		AuthServiceURL:    getEnv("AUTH_SERVICE_URL", "http://localhost:7777"),
		ProductServiceURL: getEnv("PRODUCT_SERVICE_URL", "http://localhost:6666"),
	}
}

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}
