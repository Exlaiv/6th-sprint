package service

import (
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)

	if trimmed == "" {
		return "", nil
	}

	// Провека, является ли строка кодом Морзе
	isMorse := true
	for _, r := range trimmed {
		if r != '.' && r != '-' && r != ' ' && r != '\n' && r != '\r' && r != '\t' {
			isMorse = false
			break
		}
	}

	if isMorse {
		return morse.ToText(trimmed), nil
	}
	return morse.ToMorse(trimmed), nil
}
