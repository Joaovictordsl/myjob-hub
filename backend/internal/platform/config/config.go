// Package config lê a configuração das variáveis de ambiente.
package config

import "os"

type Config struct {
	Addr        string // endereço HTTP, ex.: ":8080"
	DatabaseURL string // DSN do Postgres
	CORSOrigin  string // origem do frontend liberada no CORS
}

func Load() Config {
	return Config{
		Addr:        env("API_ADDR", ":8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://myjob:myjob@localhost:5432/myjob?sslmode=disable"),
		CORSOrigin:  env("CORS_ORIGIN", "http://localhost:5173"),
	}
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
