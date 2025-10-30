package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func DetectAndConvert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", fmt.Errorf("input is empty")
	}

	if isMorse(trimmed) {
		result := morse.ToText(trimmed)
		return result, nil
	}

	result := morse.ToMorse(trimmed)
	return result, nil
}

func isMorse(s string) bool {
	allowed := ".-/ "
	for _, r := range s {
		if !strings.ContainsRune(allowed, r) {
			return false
		}
	}
	return len(s) > 0
}
