package downloader

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type YouTubeDownloader struct {
	timeout time.Duration
}

func NewYouTubeDownloader(timeout time.Duration) *YouTubeDownloader {
	return &YouTubeDownloader{timeout: timeout}
}

func (d *YouTubeDownloader) Download(ctx context.Context, rawURL, outputDir string) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	outputTemplate := filepath.Join(outputDir, "source.%(ext)s")
	args := []string{
		"-x",
		"--audio-format", "wav",
		"--no-playlist",
		"-o", outputTemplate,
		rawURL,
	}

	cmd := exec.CommandContext(runCtx, "yt-dlp", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		detail := stderr.String()
		if detail == "" {
			detail = err.Error()
		}
		return "", fmt.Errorf("yt-dlp failed: %s", detail)
	}

	path, err := findDownloadedFile(outputDir)
	if err != nil {
		return "", err
	}

	return path, nil
}

func findDownloadedFile(dir string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", fmt.Errorf("read download dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, "source.") {
			return filepath.Join(dir, name), nil
		}
	}

	return "", fmt.Errorf("yt-dlp did not produce an output file")
}
