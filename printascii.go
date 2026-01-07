package main

import (
	"fmt"
	"strings"
)


type Part struct {
	Text    string
	Colored bool
}

func printAsciiLine(asciiParts [][]string) {
	for i := 0; i < 8; i++ {
		for _, ascii := range asciiParts {
			if ascii != nil {
				fmt.Print(ascii[i])
			}
		}
		fmt.Println()
	}
}

func Split(word, substr string) []Part {
	var parts []Part


	if substr == "" {
		return append(parts, Part{Text: word, Colored: true})
	}

	for {
		index := strings.Index(word, substr)
		if index == -1 {
			if word != "" {
				parts = append(parts, Part{Text: word, Colored: false})
			}
			break
		}

		if index > 0 {
			parts = append(parts, Part{
				Text:    word[:index],
				Colored: false,
			})
		}

		parts = append(parts, Part{
			Text:    word[index : index+len(substr)],
			Colored: true,
		})

		word = word[index+len(substr):]
	}

	return parts
}
