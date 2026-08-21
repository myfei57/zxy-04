// Package config manages configuration templates and versions.
package config

import (
	"errors"
	"strings"
)

// ErrInvalidContent is returned when config content is empty or oversized.
var ErrInvalidContent = errors.New("invalid config content")

const maxContentBytes = 64 * 1024

// ValidateContent rejects empty or oversized config content.
func ValidateContent(content string) error {
	if strings.TrimSpace(content) == "" {
		return ErrInvalidContent
	}
	if len(content) > maxContentBytes {
		return ErrInvalidContent
	}
	return nil
}

// NormalizeContent trims surrounding whitespace.
func NormalizeContent(content string) string {
	return strings.TrimSpace(content)
}

// LineCount returns the number of lines in a config.
func LineCount(content string) int {
	if content == "" {
		return 0
	}
	return strings.Count(content, "\n") + 1
}

// KeyValuePairs parses simple key=value config lines.
func KeyValuePairs(content string) map[string]string {
	out := make(map[string]string)
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		out[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}
	return out
}
