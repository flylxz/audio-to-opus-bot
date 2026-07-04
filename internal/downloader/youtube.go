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

func (d *YouTubeDownloader) Download(ctx context.Context, rawURL, outputDir string) (Result, error) {
	runCtx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	title, err := d.fetchTitle(runCtx, rawURL)
	if err != nil {
		title = "youtube-audio"
	}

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
		return Result{}, fmt.Errorf("yt-dlp failed: %s", detail)
	}

	path, err := findDownloadedFile(outputDir)
	if err != nil {
		return Result{}, err
	}

	return Result{
		Path:         path,
		OriginalName: title,
	}, nil
}

func (d *YouTubeDownloader) fetchTitle(ctx context.Context, rawURL string) (string, error) {
	cmd := exec.CommandContext(ctx, "yt-dlp", "--print", "title", "--no-playlist", rawURL)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		detail := stderr.String()
		if detail == "" {
			detail = err.Error()
		}
		return "", fmt.Errorf("yt-dlp title lookup failed: %s", detail)
	}

	title := SanitizeFileName(strings.TrimSpace(stdout.String()))
	if title == "" {
		return "", fmt.Errorf("yt-dlp returned empty title")
	}

	return title, nil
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
