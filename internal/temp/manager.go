package temp

import (
	"fmt"
	"os"
)

type Manager struct {
	baseDir string
}

func NewManager(baseDir string) *Manager {
	return &Manager{baseDir: baseDir}
}

func (m *Manager) CreateJobDir() (string, error) {
	dir, err := os.MkdirTemp(m.baseDir, "opus-bot-*")
	if err != nil {
		return "", fmt.Errorf("create temp dir: %w", err)
	}
	return dir, nil
}

func RemoveAll(dir string) {
	if dir == "" {
		return
	}
	_ = os.RemoveAll(dir)
}
