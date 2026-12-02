package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Addr               string
	CORSAllowedOrigins []string
	MaxBodyBytes       int64
	RateLimitPerMinute int
}

func Load() (Config, error) {
	origins, err := parseOrigins(env("CORS_ALLOWED_ORIGINS", "http://localhost:3000"))
	if err != nil {
		return Config{}, fmt.Errorf("CORS_ALLOWED_ORIGINS: %w", err)
	}

	maxBody, err := positiveNumber("MAX_BODY_BYTES", 1<<20)
	if err != nil {
		return Config{}, err
	}

	rateLimit, err := positiveNumber("RATE_LIMIT_PER_MINUTE", 300)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Addr:               env("HTTP_ADDR", "127.0.0.1:8080"),
		CORSAllowedOrigins: origins,
		MaxBodyBytes:       maxBody,
		RateLimitPerMinute: int(rateLimit),
	}, nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func positiveNumber(key string, fallback int64) (int64, error) {
	value := env(key, "")
	if value == "" {
		return fallback, nil
	}

	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil || number <= 0 {
		return 0, fmt.Errorf("%s: нужно положительное целое число, получено %q", key, value)
	}
	return number, nil
}

func parseOrigins(value string) ([]string, error) {
	var origins []string
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}

		parsed, err := url.Parse(item)
		invalid := err != nil ||
			(parsed.Scheme != "http" && parsed.Scheme != "https") ||
			parsed.Host == "" ||
			parsed.Path != "" ||
			parsed.RawQuery != "" ||
			parsed.Fragment != "" ||
			parsed.User != nil
		if invalid {
			return nil, fmt.Errorf("некорректный адрес %q, нужен вид https://example.com", item)
		}
		origins = append(origins, parsed.Scheme+"://"+strings.ToLower(parsed.Host))
	}

	if len(origins) == 0 {
		return nil, errors.New("список адресов пуст")
	}
	return origins, nil
}
