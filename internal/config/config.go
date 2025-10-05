// package config

// import (
// 	"fmt"
// 	"os"
// 	"time"

// 	"github.com/joho/godotenv"
// )

// type Config struct {
// 	Env      string
// 	HTTPAddr string
// 	DB       DBConfig
// }

// type DBConfig struct {
// 	Host     string
// 	Port     string
// 	Name     string
// 	User     string
// 	Pass     string
// 	SSLMode  string
// 	MaxConns int32
// 	MaxIdle  int32
// 	LifeTime time.Duration
// }

// func Load() (Config, error) {
// 	// load .env (optional in production)
// 	_ = godotenv.Load()

// 	// parse DB lifetime
// 	life, err := time.ParseDuration(get("DB_MAX_CONN_LIFETIME", "30m"))
// 	if err != nil {
// 		return Config{}, err
// 	}

// 	return Config{
// 		Env:      get("APP_ENV", "dev"),
// 		HTTPAddr: get("HTTP_ADDR", ":8080"),
// 		DB: DBConfig{
// 			Host:     get("DB_HOST", "localhost"),
// 			Port:     get("DB_PORT", "5432"),
// 			Name:     get("DB_NAME", "app"),
// 			User:     get("DB_USER", "app"),
// 			Pass:     get("DB_PASS", "secret"),
// 			SSLMode:  get("DB_SSLMODE", "disable"),
// 			MaxConns: mustAtoi32(get("DB_MAX_CONNS", "10")),
// 			MaxIdle:  mustAtoi32(get("DB_MAX_IDLE_CONNS", "5")),
// 			LifeTime: life,
// 		},
// 	}, nil
// }

// // DSN builds postgres connection string
// func (c Config) DSN() string {
// 	return fmt.Sprintf(
// 		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
// 		c.DB.User, c.DB.Pass, c.DB.Host, c.DB.Port, c.DB.Name, c.DB.SSLMode,
// 	)
// }

// // helper for env vars
// func get(k, def string) string {
// 	if v := os.Getenv(k); v != "" {
// 		return v
// 	}
// 	return def
// }

//	func mustAtoi32(s string) int32 {
//		var n int
//		_, err := fmt.Sscanf(s, "%d", &n)
//		if err != nil {
//			panic(err)
//		}
//		return int32(n)
//	}
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env      string
	HTTPAddr string
	DB       DBConfig
}

type DBConfig struct {
	URL      string // DATABASE_URL (opsional)
	Host     string
	Port     string
	Name     string
	User     string
	Pass     string
	SSLMode  string
	MaxConns int
	MaxIdle  int
	LifeTime time.Duration
}

func Load() (Config, error) {
	get := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	atoi := func(k string, def int) int {
		if v := os.Getenv(k); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
		return def
	}
	dur := func(k string, def time.Duration) time.Duration {
		if v := os.Getenv(k); v != "" {
			if d, err := time.ParseDuration(v); err == nil {
				return d
			}
		}
		return def
	}

	cfg := Config{
		Env:      get("APP_ENV", "dev"),
		HTTPAddr: get("HTTP_ADDR", ":8080"),
		DB: DBConfig{
			URL:      os.Getenv("DATABASE_URL"), // <— ambil langsung
			Host:     get("DB_HOST", "localhost"),
			Port:     get("DB_PORT", "5432"),
			Name:     get("DB_NAME", "app"),
			User:     get("DB_USER", "app"),
			Pass:     get("DB_PASS", "secret"),
			SSLMode:  get("DB_SSLMODE", "disable"),
			MaxConns: atoi("DB_MAX_CONNS", 10),
			MaxIdle:  atoi("DB_MAX_IDLE_CONNS", 5),
			LifeTime: dur("DB_MAX_CONN_LIFETIME", 30*time.Minute),
		},
	}
	return cfg, nil
}

// DSN memilih DATABASE_URL kalau ada; fallback ke komponen terpisah
func (c Config) DSN() string {
	if c.DB.URL != "" {
		return c.DB.URL
	}
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DB.User, c.DB.Pass, c.DB.Host, c.DB.Port, c.DB.Name, c.DB.SSLMode,
	)
}
