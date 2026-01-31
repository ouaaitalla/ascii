package main

import (
	"fmt"
	"strings"
)

var buff []string = make([]string, 8)

func printUsageMessage() {
	fmt.Println("Usage: go run . [OPTION] [STRING]")
	fmt.Println()
	fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
}

func IsOnlyNewLines(input string) bool {
	for _, c := range input {
		if c != '\n' {
			return false
		}
	}
	return true
}

func build(s, color string) {
	subs := strings.Split(s, "\n")
	for j, sub := range subs {
		// handling empty lines
		if sub == "" && (j == 0 && len(buff[0]) == 0 || j > 0 && j < len(subs)-1) {
			builder.WriteString("\n")
			continue
		}

		ascii := wordToAscii(sub, color)
		if j == 0 {
			for x := range 8 {
				buff[x] += ascii[x]
			}
		} else {
			buff = ascii
		}
		if j < len(subs)-1 {
			for y, line := range buff {
				builder.WriteString(line + "\n")
				buff[y] = ""
			}
		}
	}
}

func asciiBuilder(parts []string, substr, color string) {
	// need to check all cases of newline position !!!!!!!!
	for i, part := range parts {
		if i > 0 {
			build(substr, color)
		}
		if part != "" {
			build(part, "")
		}
	}

	if len(buff[0]) > 0 {
		for _, line := range buff {
			builder.WriteString(line + "\n")
		}
	}
}

func wordToAscii(str, color string) []string {
	result := make([]string, 8) // use strings.Builder and non-ascii/printable chars
	for _, c := range str {
		if c < 32 || c > 126 {
			return nil
		}
		index := int(c - 32)
		offset := (index * 9) + 1 // banner start line
		for i := range 8 {
			result[i] += banner[offset+i]
		}
	}
	// add color prefixes and suffixes
	if color != "" {
		for i := range 8 {
			result[i] = ansiColors[color] + result[i] + resetColor
		}
	}
	return result
}
