package scrabblescore

import "strings"

func value(char rune) int {
	switch char {
	case 'Q', 'Z':
		return 10
	case 'J', 'X':
		return 8
	case 'K':
		return 5
	case 'F', 'H', 'V', 'W', 'Y':
		return 4
	case 'B', 'C', 'M', 'P':
		return 3
	case 'D', 'G':
		return 2
	}
	return 1
}

func Score(word string) int {
	score := 0
	for _, v := range []rune(strings.ToUpper(word)) {
		score += value(v)
	}
	return score
}
