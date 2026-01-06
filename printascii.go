package main

import (
	"fmt"
	"strings"
)

func PrintASCII(lines []string, argment string) {
	argment = strings.ReplaceAll(argment, "\\n", "\n")
	// for change "\\n" how is main two carcter by "\n" ho is main new line
	JustNewlines := true
	for _, char := range argment {
		if char != '\n' {
			JustNewlines = false
			break
		}
	}

	if JustNewlines {
		for range argment {
			fmt.Println()
		}
		return
	}
	words := strings.Split(argment, "\n")

	for _, word := range words {
		if word == "" {
			fmt.Println()
		} else {
			TcheckPlace(lines, word)
		}
	}
}
