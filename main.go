package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("error in numbre argment")
		return
	}

	argment:= os.Args[1]
	if len(argment) == 0 {
		return
	}

	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("error")
		return
	}

	lines := strings.Split(string(data), "\n")

	PrintASCII(lines, argment)
}
