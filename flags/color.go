package flags

import (
	"fmt"
	"strconv"
	"strings"
)

// ANSI color codes for standard colors
var ansiColors = map[string]string{
	"black":   "\033[30m",
	"red":     "\033[31m",
	"green":   "\033[32m",
	"yellow":  "\033[33m",
	"blue":    "\033[34m",
	"magenta": "\033[35m",
	"cyan":    "\033[36m",
	"white":   "\033[37m",
	"orange":  "\033[38;2;255;165;0m",
}

const ResetColor = "\033[0m" // resets the color back to default

// Checks if a color is valid: either a standard ANSI color or RGB format
func IsValidColor(color string) bool {
	if _, ok := ansiColors[color]; ok {
		return true
	}
	return RGB(color) // check RGB format if not a standard color
}

// Checks if a string is a valid RGB color in the format rgb(r,g,b)
func RGB(color string) bool {
	if !strings.HasPrefix(color, "rgb(") || !strings.HasSuffix(color, ")") {
		return false
	}
	content := strings.TrimSuffix(strings.TrimPrefix(color, "rgb("), ")")
	split := strings.Split(content, ",")
	if len(split) != 3 {
		return false
	}
	for _, v := range split {
		n, err := strconv.Atoi(v)
		if err != nil {
			return false
		}
		if n < 0 || n > 255 { // each RGB channel must be between 0-255
			return false
		}
	}
	return true
}

// Converts a valid RGB string into an ANSI escape code
func RgbtoAnsi(color string) string {
	content := strings.TrimSuffix(strings.TrimPrefix(color, "rgb("), ")")
	parts := strings.Split(content, ",")
	r, _ := strconv.Atoi(parts[0])
	g, _ := strconv.Atoi(parts[1])
	b, _ := strconv.Atoi(parts[2])
	return fmt.Sprintf("\033[38;2;%d;%d;%dm", r, g, b) // 24-bit true color ANSI code
}

// Returns the ANSI code for a color string, supporting both standard and RGB colors
func GetColorCode(color string) string {
	if ansi, ok := ansiColors[color]; ok {
		return ansi // standard ANSI color
	}
	if RGB(color) {
		return RgbtoAnsi(color) // RGB color
	}
	return "" // invalid color
}
