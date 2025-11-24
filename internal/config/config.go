package config

import (
	"os"
)

type Config struct {
	ServerPort    string
	MongoURI      string
	MongoDB       string
	KeycloakURL   string
	KeycloakRealm string
	KeycloakClient string
	KeycloakSecret string
}

func Load() *Config {
	return &Config{
		ServerPort:     getEnv("SERVER_PORT", "8080"),
		MongoURI:       getEnv("MONGO_URI", "mongodb://admin:admin_password@mongodb:27017"),
		MongoDB:        getEnv("MONGO_DB", "auth_db"),
		KeycloakURL:    getEnv("KEYCLOAK_URL", "http://keycloak:8080"),
		KeycloakRealm:  getEnv("KEYCLOAK_REALM", "master"),
		KeycloakClient: getEnv("KEYCLOAK_CLIENT", "auth-service"),
		KeycloakSecret: getEnv("KEYCLOAK_SECRET", ""),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
