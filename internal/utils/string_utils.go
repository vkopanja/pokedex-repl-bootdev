package utils

import (
	"strings"
)

func CleanInput(text string) []string {
	if text == "" {
		return []string{}
	}

	return strings.Fields(text)
}
