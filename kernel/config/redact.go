package config

import "strings"

var sensitiveKeyMarkers = []string{"password", "secret", "key", "token"}

func redactValue(key string, value any) any {
	k := strings.ToLower(key)
	for _, marker := range sensitiveKeyMarkers {
		if strings.Contains(k, marker) {
			return "[REDACTED]"
		}
	}
	return value
}
