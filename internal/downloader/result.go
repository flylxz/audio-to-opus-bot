package downloader

import (
	"mime"
	"net/url"
	"path"
	"strings"
	"unicode/utf8"
)

const maxOutputNameRunes = 100

type Result struct {
	Path         string
	OriginalName string
}

func OutputOpusName(original string) string {
	base := SanitizeFileName(original)
	if base == "" {
		return "converted.opus"
	}

	stem := strings.TrimSuffix(base, path.Ext(base))
	stem = strings.TrimSpace(stem)
	if stem == "" {
		return "converted.opus"
	}

	return truncateRunes(stem, maxOutputNameRunes) + ".opus"
}

func SanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}

	name = path.Base(name)
	name = strings.ReplaceAll(name, "/", "_")
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|', '\x00':
			return -1
		default:
			return r
		}
	}, name)

	return strings.TrimSpace(name)
}

func OriginalNameFromURL(rawURL string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}

	name := path.Base(parsed.Path)
	if decoded, err := url.PathUnescape(name); err == nil {
		name = decoded
	}

	name = SanitizeFileName(name)
	if name == "" || name == "." {
		return ""
	}

	return name
}

func OriginalNameFromContentDisposition(header string) string {
	if header == "" {
		return ""
	}

	_, params, err := mime.ParseMediaType(header)
	if err != nil {
		return fallbackFilenameFromHeader(header)
	}

	if encoded, ok := params["filename*"]; ok {
		if name := parseRFC5987Filename(encoded); name != "" {
			return SanitizeFileName(name)
		}
	}

	if name, ok := params["filename"]; ok {
		return SanitizeFileName(name)
	}

	return ""
}

func fallbackFilenameFromHeader(header string) string {
	lower := strings.ToLower(header)
	idx := strings.Index(lower, "filename=")
	if idx == -1 {
		return ""
	}

	value := strings.TrimSpace(header[idx+len("filename="):])
	value = strings.Trim(value, `";`)
	return SanitizeFileName(value)
}

func parseRFC5987Filename(value string) string {
	parts := strings.SplitN(value, "''", 2)
	if len(parts) != 2 {
		return SanitizeFileName(value)
	}

	decoded, err := url.PathUnescape(parts[1])
	if err != nil {
		return SanitizeFileName(parts[1])
	}

	return SanitizeFileName(decoded)
}

func truncateRunes(value string, limit int) string {
	if utf8.RuneCountInString(value) <= limit {
		return value
	}

	runes := []rune(value)
	return string(runes[:limit])
}
