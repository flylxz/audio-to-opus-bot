package downloader

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type HTTPDownloader struct {
	client  *http.Client
	timeout time.Duration
}

func NewHTTPDownloader(timeout time.Duration) *HTTPDownloader {
	return &HTTPDownloader{
		client:  &http.Client{Timeout: timeout},
		timeout: timeout,
	}
}

func (d *HTTPDownloader) Download(ctx context.Context, rawURL, outputDir string) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(runCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "audio-to-opus-bot/1.0")

	resp, err := d.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("download failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("download failed: HTTP %d", resp.StatusCode)
	}

	ext := extensionFromResponse(rawURL, resp)
	outputPath := filepath.Join(outputDir, "source"+ext)

	file, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("create output file: %w", err)
	}
	defer file.Close()

	if _, err := io.Copy(file, resp.Body); err != nil {
		return "", fmt.Errorf("write output file: %w", err)
	}

	return outputPath, nil
}

func extensionFromResponse(rawURL string, resp *http.Response) string {
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		switch {
		case strings.Contains(ct, "mpeg"), strings.Contains(ct, "mp3"):
			return ".mp3"
		case strings.Contains(ct, "wav"):
			return ".wav"
		case strings.Contains(ct, "mp4"), strings.Contains(ct, "m4a"):
			return ".m4a"
		case strings.Contains(ct, "ogg"):
			return ".ogg"
		case strings.Contains(ct, "webm"):
			return ".webm"
		case strings.Contains(ct, "flac"):
			return ".flac"
		}
	}

	ext := strings.ToLower(filepathExt(rawURL))
	if ext != "" {
		return ext
	}

	return ".bin"
}
