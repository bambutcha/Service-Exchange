package config

import (
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	ContractAddress string
	RPCURL         string
	PrivateKey     string
}

func Load() *Config {
	// Загружаем .env файл если он существует
	envPath := ".env"
	if _, err := os.Stat(envPath); err == nil {
		godotenv.Load(envPath)
	} else {
		// Пробуем найти .env в родительской директории (если запускаем из cmd/)
		parentEnv := filepath.Join("..", ".env")
		if _, err := os.Stat(parentEnv); err == nil {
			godotenv.Load(parentEnv)
		}
	}

	return &Config{
		Port:            getEnv("PORT", "8080"),
		ContractAddress: getEnv("CONTRACT_ADDRESS", ""),
		RPCURL:          getEnv("RPC_URL", "http://localhost:8545"),
		PrivateKey:      getEnv("PRIVATE_KEY", ""),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

