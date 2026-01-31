package main

import (
	"fmt"
	"os"
	"strings"
)

var (
	banner  []string
	builder strings.Builder
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 4 {
		printUsageMessage()
		return
	}

	var input string = os.Args[len(os.Args)-1]
	if input == "" {
		return
	}

	var color string
	var substr string

	if len(os.Args) > 2 {
		if !strings.HasPrefix(os.Args[1], "--color=") {
			printUsageMessage()
			return
		}
		color = strings.TrimPrefix(os.Args[1], "--color=")
		if !IsValidColor(color) {
			printUsageMessage()
			return
		}
		if len(os.Args) == 4 {
			substr = os.Args[2]
		}
	}

	bytes, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("error reading banner file")
		return
	}
	banner = strings.Split(string(bytes), "\n")

	input = strings.ReplaceAll(input, "\\n", "\n")
	substr = strings.ReplaceAll(substr, "\\n", "\n")

	// handling if only newlines
	// if IsOnlyNewLines(input) {
	// 	input = input[1:]
	// }

	if color == "" || substr == "" {
		if err := build(input, color); err != nil { // should be done also with ascii builder
			fmt.Println("Error:", err)
			return
		}
		if len(buff[0]) > 0 {
			for _, line := range buff {
				builder.WriteString(line + "\n")
			}
		} else if !IsOnlyNewLines(input) { // input != "" && input[len(input)-1] == '\n' {
			builder.WriteString("\n")
		}
	} else {
		// strings.Split starts to search for the next substring from the end of the previous
		parts := strings.Split(input, substr)
		if err := asciiBuilder(parts, substr, color); err != nil {
			fmt.Println("Error:", err)
			return
		}
	}

	fmt.Print(builder.String())
}
