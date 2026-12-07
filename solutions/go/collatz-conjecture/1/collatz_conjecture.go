package collatzconjecture

import "errors"

func CollatzConjecture(n int) (int, error) {
	if (n < 1) {
		return 0, errors.New("Number must be >= 1")
	}
	
	count := 0
	val := n

	for (val != 1) {
		if (val%2 == 0){
			val /= 2
		} else {
			val *= 3
			val++
		}
		count++
	}

	return count, nil
}
