package armstrongnumbers

import (
	"math"
)

func IsNumber(n int) bool {
	sum := 0
	length := 0
	for temp := n; temp > 0; temp/=10 {
		length++
	}

	for temp := n; temp > 0; temp /= 10 {
		i := temp%10
		sum += int(math.Pow(float64(i), float64(length)))
	}

	return sum == n
}
