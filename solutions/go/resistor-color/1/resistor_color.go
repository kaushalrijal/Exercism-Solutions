package resistorcolor

// Colors returns the list of all colors.
func Colors() []string {
	colors := []string{
		"black", 
		"brown",
		"red",
		"orange",
		"yellow",
		"green",
		"blue",
		"violet",
		"grey",
		"white",
	}

	return colors
}

// ColorCode returns the resistance value of the given color.
func ColorCode(color string) int {
	c := Colors()

	for idx, val := range c {
		if val == color {
			return idx
		}
	}

	return -1
}
