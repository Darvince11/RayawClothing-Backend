package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                string
	DbUrl               string
	AuthConfig          *AuthConfig
	PaystackSecretKey   string
	PaystackCallbackUrl string
	ResendApiKey        string
	EmailFrom           string
}

func Init() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading environmental variables:", err)
	}

	authConfig := AuthConfig{JWTSecretKey: getEnv("JWT_SECRETKEY", "")}

	return &Config{
		Port:                getEnv("PORT", "8080"),
		DbUrl:               getEnv("DATABASE_URL", ""),
		AuthConfig:          &authConfig,
		PaystackSecretKey:   getEnv("PAYSTACK_SECRET_KEY", ""),
		PaystackCallbackUrl: getEnv("PAYSTACK_CALLBACK_URL", ""),
		ResendApiKey:        getEnv("RESEND_API_KEY", ""),
		EmailFrom:           getEnv("EMAIL_FROM", ""),
	}

}

func getEnv(key, fallback string) string {
	env := os.Getenv(key)
	if env == "" {
		return fallback
	}
	return env
}
