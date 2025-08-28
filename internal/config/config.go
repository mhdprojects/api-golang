package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	Env              string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPass           string
	DBName           string
	DBSSL            string
	JWTSecret        string
	JWTAccessTTLMin  int
	JWTRefreshTTLHrs int
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		Port:             getenv("APP_PORT", "8080"),
		Env:              getenv("APP_ENV", "dev"),
		DBHost:           getenv("DB_HOST", "localhost"),
		DBPort:           getenv("DB_PORT", "5432"),
		DBUser:           getenv("DB_USER", "postgres"),
		DBPass:           getenv("DB_PASS", "postgres"),
		DBName:           getenv("DB_NAME", "mydb"),
		DBSSL:            getenv("DB_SSLMODE", "disable"),
		JWTSecret:        getenv("JWT_SECRET", "devsecret"),
		JWTAccessTTLMin:  atoi(getenv("JWT_ACCESS_TTL_MINUTES", "15")),
		JWTRefreshTTLHrs: atoi(getenv("JWT_REFRESH_TTL_HOURS", "168")),
	}
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		c.DBHost, c.DBUser, c.DBPass, c.DBName, c.DBPort, c.DBSSL,
	)
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func atoi(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}
