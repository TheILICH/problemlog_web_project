package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
)

const minSecretLen = 32

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
}

func Load() (Config, error) {
	var missing []string
	required := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			missing = append(missing, key)
		}
		return v
	}

	user := required("POSTGRES_USER")
	password := required("POSTGRES_PASSWORD")
	dbName := required("POSTGRES_DB")
	secret := required("JWT_SECRET")
	if len(missing) > 0 {
		return Config{}, fmt.Errorf("missing required environment variables: %s (copy .env.example to .env)", strings.Join(missing, ", "))
	}
	if len(secret) < minSecretLen {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least %d characters", minSecretLen)
	}

	host := getenv("DB_HOST", "localhost")
	port := getenv("DB_PORT", "5432")

	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + dbName,
		RawQuery: "sslmode=disable",
	}

	return Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: u.String(),
		JWTSecret:   secret,
	}, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
