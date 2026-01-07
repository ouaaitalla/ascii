package main

import (
	"fmt"
	"os"
	"strings"
)

var lines []string
var isColored bool

func main() {

	if len(os.Args) < 2 || len(os.Args) > 4 {
		printUsageMessage()
		return
	}

	var input string
	var substr string
	var color string

	if len(os.Args) == 2 {
		input = os.Args[1]
	}


	if len(os.Args) >= 3 {
		if !strings.HasPrefix(os.Args[1], "--color=") {
			printUsageMessage()
			return
		}

		isColored = true
		color = strings.TrimPrefix(os.Args[1], "--color=")

		if !IsValidColor(color) {
			printUsageMessage()
			return
		}

	
		if len(os.Args) == 3 {
			input = os.Args[2]
			substr = ""
		}

		if len(os.Args) == 4 {
			substr = os.Args[2]
			input = os.Args[3]
		}
	}

	if input == "" {
		return
	}

	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("error reading banner file")
		return
	}

	lines = strings.Split(string(data), "\n")

	input = strings.ReplaceAll(input, "\\n", "\n")
	substr = strings.ReplaceAll(substr, "\\n", "\n")
	parts := Split(input, substr)


	CheckPlace(lines, parts, color)
}


func printUsageMessage() {
	fmt.Println("Usage: go run . [OPTION] [STRING]")
	fmt.Println()
	fmt.Println("EX: go run . --color=<color> <substring to be colored> \"something\"")
}
