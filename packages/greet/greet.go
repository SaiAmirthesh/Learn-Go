package greet

import (
	"strings"
	"unicode"
)

func Hello(name string) string {
	return "Hello" + name
}

func formatName(name string) string {
	if name == "" {
		return "guest"
	} 
	trimmed := strings.TrimLeftFunc(name,unicode.IsSpace);
	return trimmed;
}