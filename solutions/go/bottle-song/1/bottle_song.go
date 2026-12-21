package bottlesong

import "strings"

func bottleWord(word string) string {
	if strings.EqualFold(word, "One") {
		return "bottle"
	}
	return "bottles"
}

func Recite(startBottles, takeDown int) []string {
	bottles := []string{"Ten", "Nine", "Eight", "Seven", "Six", "Five", "Four", "Three", "Two", "One", "no"}

	if startBottles < 1 || startBottles > 10 || takeDown < 1 {
		return []string{}
	}

	start := len(bottles) - 1 - startBottles
	maxVerses := len(bottles) - 1 - start
	if takeDown > maxVerses {
		takeDown = maxVerses
	}
	end := start + takeDown

	output := make([]string, 0, takeDown*5)

	for i := start; i < end; i++ {
		current := bottles[i]
		currentNoun := bottleWord(current)

		next := strings.ToLower(bottles[i+1])
		nextNoun := bottleWord(next)

		line1 := current + " green " + currentNoun + " hanging on the wall,"
		line3 := "And if one green bottle should accidentally fall,"
		line4 := "There'll be " + next + " green " + nextNoun + " hanging on the wall."

		output = append(output, line1, line1, line3, line4)

		if i < end-1 {
			output = append(output, "")
		}
	}

	return output
}