package isogram

import "strings"

func IsIsogram(word string) bool {
	viewed := make(map[rune]bool)
	w := strings.ToLower(word)
	for _, val := range w {
		_, exists := viewed[val]
		if exists && val != ' ' && val != '-'{
			return false
		} else {
			viewed[val] = true
		}
	}
	return true
}
