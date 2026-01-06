package main

import (
	"fmt"
)

func TcheckPlace(lines []string, word string) {
	result := make([]string, 8)

	for _, v := range word {
		// if v is not printble
		if v < 32 || v > 126 {
			fmt.Println("not printble")
			return
		}
		// for detcter place
		index := int(v - 32)
		place := (index * 9) +1
		// +1 for rmove the  "\n"
		for i := 0; i < 8; i++ {
			result[i] += lines[place+i]
			// stoker line by line in resulte[i]
		}
	}

	for i := 0; i < 8; i++ {
		fmt.Println(result[i])
		// print line par line 
	}
	
}
