package main

var ansiColors = map[string]string{
	"black":   "\033[30m",
	"red":     "\033[31m",
	"green":   "\033[32m",
	"yellow":  "\033[33m",
	"blue":    "\033[34m",
	"magenta": "\033[35m",
	"cyan":    "\033[36m",
	"white":   "\033[37m",
}

const resetColor = "\033[0m"

// Checks if color is valid (found in our color library)
func IsValidColor(color string) bool {
	_, ok := ansiColors[color]
	return ok
}
