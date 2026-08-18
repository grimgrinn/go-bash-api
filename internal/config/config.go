package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	CallbackHost string
	PortCreate   string
	PortCallback string
}

func Load() *Config {

	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system env")
	}

	return &Config{
		CallbackHost: getEnv("CALLBACK_HOST", "localhost"),
		PortCreate:   getEnv("SERVER_PORT_1", "8080"),
		PortCallback: getEnv("SERVER_PORT_2", "8081"),
	}
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok && val != "" {
		return val
	}
	return defaultVal
}
