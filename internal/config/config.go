package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	TelegramBotToken  string
	MaxConcurrentJobs int
	DownloadTimeout   time.Duration
	FfmpegTimeout     time.Duration
	TempDir           string
	PendingJobTTL     time.Duration
}

func Load() (Config, error) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return Config{}, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}

	maxJobs := envInt("MAX_CONCURRENT_JOBS", 3)
	downloadSec := envInt("DOWNLOAD_TIMEOUT_SEC", 300)
	ffmpegSec := envInt("FFMPEG_TIMEOUT_SEC", 120)
	pendingTTLMin := envInt("PENDING_JOB_TTL_MIN", 10)

	tempDir := os.Getenv("TEMP_DIR")
	if tempDir == "" {
		tempDir = os.TempDir()
	}

	return Config{
		TelegramBotToken:  token,
		MaxConcurrentJobs: maxJobs,
		DownloadTimeout:   time.Duration(downloadSec) * time.Second,
		FfmpegTimeout:     time.Duration(ffmpegSec) * time.Second,
		TempDir:           tempDir,
		PendingJobTTL:     time.Duration(pendingTTLMin) * time.Minute,
	}, nil
}

func envInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}
