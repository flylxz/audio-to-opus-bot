package downloader

import (
	"fmt"
	"net/url"
	"strings"
)

type URLType int

const (
	URLTypeUnknown URLType = iota
	URLTypeYouTube
	URLTypeDirect
)

var audioExtensions = map[string]struct{}{
	".mp3": {}, ".wav": {}, ".m4a": {}, ".ogg": {}, ".flac": {},
	".aac": {}, ".wma": {}, ".opus": {}, ".webm": {},
}

func Classify(rawURL string) (URLType, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return URLTypeUnknown, fmt.Errorf("invalid URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return URLTypeUnknown, fmt.Errorf("URL must start with http:// or https://")
	}
	if parsed.Host == "" {
		return URLTypeUnknown, fmt.Errorf("URL must include a host")
	}

	host := strings.ToLower(parsed.Hostname())
	if isYouTubeHost(host) {
		return URLTypeYouTube, nil
	}

	ext := strings.ToLower(filepathExt(parsed.Path))
	if _, ok := audioExtensions[ext]; ok {
		return URLTypeDirect, nil
	}

	return URLTypeDirect, nil
}

func isYouTubeHost(host string) bool {
	switch host {
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com", "youtu.be":
		return true
	default:
		return strings.HasSuffix(host, ".youtube.com")
	}
}

func filepathExt(path string) string {
	idx := strings.LastIndex(path, ".")
	if idx == -1 {
		return ""
	}
	return path[idx:]
}
