package main

import "strings"

func CheckPlace(lines []string, parts []Part, color string) {

	var currentLine [][]string

	for _, part := range parts {
		partColor := ""
		if isColored && part.Colored {
			partColor = color
		}


		subLines := strings.Split(part.Text, "\n")

		for i, sub := range subLines {
			ascii := buildASCII(lines, sub, partColor)

			if i > 0 {
				
				printAsciiLine(currentLine)
				currentLine = nil
			}

			currentLine = append(currentLine, ascii)
		}
	}


	if len(currentLine) > 0 {
		printAsciiLine(currentLine)
	}
}
