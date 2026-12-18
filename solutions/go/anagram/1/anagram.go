package anagram

import (
	"strings"
)

func Detect(subject string, candidates []string) []string {
	subject = strings.ToLower(subject)
	set := make(map[rune]int)

	for _, val := range []rune(subject) {
		set[val]++
	}

	anagrams := make([]string, 0)


	for _, candidate := range candidates {
		lowerCan := strings.ToLower(candidate)

		if lowerCan == subject || len([]rune(lowerCan)) != len([]rune(subject)) {
            continue
        }

		canSet := make(map[rune]int)
		
		for _, ch := range lowerCan {
			canSet[ch]++
		}

		if len(set) != len(canSet) {
			continue
		}

		valid := true
		for ch, count := range set {
			if canSet[ch] != count {
				valid = false
			}
		}

		if valid {
			anagrams = append(anagrams, candidate)
		}
	}

	return anagrams
}
