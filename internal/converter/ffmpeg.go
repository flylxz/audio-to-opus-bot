package converter

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"
)

type Converter struct {
	timeout time.Duration
}

func NewConverter(timeout time.Duration) *Converter {
	return &Converter{timeout: timeout}
}

func (c *Converter) ToOpus(ctx context.Context, inputPath, outputDir string, preset Preset) (string, error) {
	outputPath := filepath.Join(outputDir, "converted.opus")

	runCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	args := []string{
		"-y",
		"-i", inputPath,
		"-c:a", "libopus",
		"-b:a", preset.Bitrate,
		"-application", preset.Application,
		"-vbr", "on",
		outputPath,
	}

	cmd := exec.CommandContext(runCtx, "ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		detail := stderr.String()
		if detail == "" {
			detail = err.Error()
		}
		return "", fmt.Errorf("ffmpeg failed: %s", detail)
	}

	return outputPath, nil
}
