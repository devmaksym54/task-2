package config

import (
	"os"
	"strconv"
	"strings"
)

type GlobalConfig struct {
	SpannerProject      string
	SpannerInstance     string
	SpannerDatabase     string
	SpannerEmulatorHost string
	MigrationsDir       string
	KafkaBrokers        []string
	KafkaTopic          string
}

func (c *GlobalConfig) DatabasePath() string {
	return "projects/" + c.SpannerProject + "/instances/" + c.SpannerInstance + "/databases/" + c.SpannerDatabase
}

func LoadFromEnv() GlobalConfig {
	return GlobalConfig{
		SpannerProject:      getEnv("SPANNER_PROJECT", "test-project"),
		SpannerInstance:     getEnv("SPANNER_INSTANCE", "test-instance"),
		SpannerDatabase:     getEnv("SPANNER_DATABASE", "orders"),
		SpannerEmulatorHost: os.Getenv("SPANNER_EMULATOR_HOST"),
		MigrationsDir:       getEnv("MIGRATIONS_DIR", "migrations"),
		KafkaBrokers:        strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaTopic:          getEnv("KAFKA_TOPIC", "order-events"),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}
