package hamming

import "errors"

func Distance(a, b string) (int, error) {
	var dist int
	if len(a) != len(b) {
		return dist, errors.New("Two strands must be of equal length")
	}
	for i:=0; i < len(a); i++ {
		if a[i] != b[i] {
			dist++;
		}
	}
	return dist, nil
}
