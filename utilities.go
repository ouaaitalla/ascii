package main

import (
	"errors"
	"fmt"
	"strings"

	"ascii-art-color/flags"
)

var buff []string = make([]string, 8)

func printUsageMessage() {
	fmt.Println("Usage: go run . [OPTION] [STRING]")
	fmt.Println()
	fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
}

// Checks if string contains only newline characters
func finalizeBuild(input string) {
	if len(buff[0]) > 0 {
		for _, line := range buff {
			builder.WriteString(line + "\n")
		}
	}
	// handling only newlines
	// appends newline only if input doesn't contain only newlines
	for _, c := range input {
		if c != '\n' && input[len(input)-1] == '\n' {
			builder.WriteString("\n")
			break
		}
	}
}

// Builds Ascii representation of provided part in buff,
// and appends it to builder for each newline
// Returns error in case of unsupported characters
func build(s, color string) error {
	subs := strings.Split(s, "\n")
	for j, sub := range subs {
		// handling empty lines
		if sub == "" && (j == 0 && len(buff[0]) == 0 || j > 0 && j < len(subs)-1) {
			builder.WriteString("\n")
			continue
		}

		ascii := wordToAscii(sub, color)
		if ascii == nil {
			return errors.New("non-ascii/non-printable characters are not supported")
		}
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
	return nil
}

// Builds Ascii representation of provided input
// Returns error in case of unsupported characters
func asciiBuilder(input string, substr, color string) error {
	if substr == "" {
		if err := build(input, color); err != nil {
			return err
		}
		finalizeBuild(input)
		return nil
	}

	// strings.Split starts to search for the next substring from the end of the previous
	parts := strings.Split(input, substr)
	for i, part := range parts {
		if i > 0 {
			if err := build(substr, color); err != nil {
				return err
			}
		}
		if part != "" {
			if err := build(part, ""); err != nil {
				return err
			}
		}
	}
	finalizeBuild(input)
	return nil
}

// Converts a string that contains no newline character to its ascii representation
// Returns a slice of 8 strings
func wordToAscii(str, color string) []string {
	result := make([]string, 8) // use strings.Builder and non-ascii/printable chars
	for _, c := range str {
		if c < 32 || c > 126 {
			return nil
		}
		index := int(c - 32)
		offset := (index * 9) + 1 // banner start line
		for i := range 8 {
			result[i] += banner_lines[offset+i]
		}
	}
	// add color prefixes and suffixes
	if color != "" && result[0] != "" {
		for i := range 8 {
			result[i] = flags.GetColorCode(color) + result[i] + flags.ResetColor
		}
	}
	return result
}
