package rnatranscription

func ToRNA(dna string) string {
	transriptionMap := map[rune]rune{
		'G':'C',
		'C':'G',
		'T':'A',
		'A':'U',
	}

	runes := []rune(dna)
	output := make([]rune, 0, len(runes))
	for _, ch := range runes {
		output = append(output, transriptionMap[ch])
	}
	return string(output)
}
