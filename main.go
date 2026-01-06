package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		printUsageMessage()
		return
	}

	var input string
	// unused temporarely
	var isColored bool
	var substr, color string

	if len(os.Args) == 2 {
		input = os.Args[1]
	} else {
		if !strings.HasPrefix(os.Args[1], "--color=") {
			printUsageMessage()
			return
		}
		isColored = true
		color = os.Args[1][len("--color="):]
		if len(os.Args) == 4 {
			substr = os.Args[2]
			input = os.Args[3]
		} else {
			input = os.Args[2]
		}
	}

	if len(input) == 0 {
		return
	}

	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("error reading banner file")
		return
	}

	lines := strings.Split(string(data), "\n")

	PrintASCII(lines, input)
}

func printUsageMessage() {
	fmt.Println("Usage: go run . [OPTION] [STRING]")
	fmt.Println()
	fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
}
