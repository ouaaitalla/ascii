package main

import (
	"fmt"
	"strings"
)

func PrintASCII(lines []string, argument string) {
	argument = strings.ReplaceAll(argument, "\\n", "\n")
	JustNewlines := true
	for _, char := range argument {
		if char != '\n' {
			JustNewlines = false
			break
		}
	}

	if JustNewlines {
		for range argument {
			fmt.Println()
		}
		return
	}
	words := strings.Split(argument, "\n")

	for _, word := range words {
		if word == "" {
			fmt.Println()
		} else {
			CheckPlace(lines, word)
		}
	}
}
