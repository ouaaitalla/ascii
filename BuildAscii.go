package main

func buildASCII(lines []string, word, color string) []string {
	result := make([]string, 8)

	for _, v := range word {
		if v < 32 || v > 126 {
			return nil
		}

		index := int(v - 32)
		place := (index * 9) + 1

		for i := 0; i < 8; i++ {
			result[i] += lines[place+i]
		}
	}

	if color != "" {
		for i := 0; i < 8; i++ {
			result[i] = ansiColors[color] + result[i] + resetColor
		}
	}

	return result
}
