package pangram

import (
	"strings"
)

func IsPangram(input string) bool {
	unique := 0
	set := make(map[rune]struct{})
	lowered := strings.ReplaceAll(strings.ToLower(input), " " ,"")
	
	for _, ch := range lowered {
		if ch >= 'a' && ch <= 'z' {
			if _, exists := set[ch]; !exists {
				unique++
				set[ch] = struct{}{}
			}
		} 
	}
	
	return unique == 26
}
