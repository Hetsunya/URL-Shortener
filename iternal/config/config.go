package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"

)

type Config struct {
	BaseURL       string
	Port          string
	MongoURI      string
	MongoDatabase string
	ShortCodeLen  int
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	port, err := strconv.Atoi(os.Getenv("SHORT_CODE_LEN"))
	if err != nil {
		return nil, fmt.Errorf("load .env: %w", err)
	}

	config := Config{
		BaseURL:       os.Getenv("BASE_URL"),
		Port:          os.Getenv("PORT"),
		MongoURI:      os.Getenv("MONGO_URI"),
		MongoDatabase: os.Getenv("MONGO_DATABASE"),
		ShortCodeLen:  port,
	}

	return &config, nil
}
