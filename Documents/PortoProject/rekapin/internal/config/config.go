package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env                    string
	HTTPPort               string
	DatabaseURL            string
	RedisURL               string
	JWTSecret              string
	TelegramWebhookSecret  string
	WhatsAppWebhookSecret  string
	ApprovalThreshold      int64
	StorageSigningKey      string
	InlineWorker           bool
	OCRTimeout             time.Duration
	ReportCacheTTL         time.Duration
	RateLimitPerMinute     int
	ReceiptMaxSizeMB       int
	DuplicateWindowDays    int
	ExportMaxRowsSync      int
	ExportJobTimeout       time.Duration
	WebhookSignatureHeader string
}

func Load() Config {
	return Config{
		Env:                    getEnv("APP_ENV", "development"),
		HTTPPort:               getEnv("HTTP_PORT", "8080"),
		DatabaseURL:            getEnv("DATABASE_URL", ""),
		RedisURL:               getEnv("REDIS_URL", ""),
		JWTSecret:              getEnv("JWT_SECRET", "dev-secret"),
		TelegramWebhookSecret:  getEnv("TELEGRAM_WEBHOOK_SECRET", ""),
		WhatsAppWebhookSecret:  getEnv("WHATSAPP_WEBHOOK_SECRET", ""),
		ApprovalThreshold:      getInt64("APPROVAL_THRESHOLD", 1000000),
		StorageSigningKey:      getEnv("STORAGE_SIGNING_KEY", ""),
		InlineWorker:           getBool("INLINE_WORKER", true),
		OCRTimeout:             getDuration("OCR_TIMEOUT", 20*time.Second),
		ReportCacheTTL:         getDuration("REPORT_CACHE_TTL", 2*time.Minute),
		RateLimitPerMinute:     getInt("RATE_LIMIT_PER_MINUTE", 60),
		ReceiptMaxSizeMB:       getInt("RECEIPT_MAX_SIZE_MB", 10),
		DuplicateWindowDays:    getInt("DUPLICATE_WINDOW_DAYS", 7),
		ExportMaxRowsSync:      getInt("EXPORT_MAX_ROWS_SYNC", 5000),
		ExportJobTimeout:       getDuration("EXPORT_JOB_TIMEOUT", 2*time.Minute),
		WebhookSignatureHeader: getEnv("WEBHOOK_SIGNATURE_HEADER", "X-Webhook-Secret"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getBool(key string, fallback bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getInt64(key string, fallback int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func getDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}
