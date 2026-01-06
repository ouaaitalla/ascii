package main

import (
	"fmt"
)

func CheckPlace(lines []string, word string) {
	result := make([]string, 8)

	for _, v := range word {
		if v < 32 || v > 126 {
			fmt.Println("not printble")
			return
		}
		index := int(v - 32)
		place := (index * 9) + 1
		for i := 0; i < 8; i++ {
			result[i] += lines[place+i]
		}
	}

	for i := 0; i < 8; i++ {
		fmt.Println(result[i])
	}
}
