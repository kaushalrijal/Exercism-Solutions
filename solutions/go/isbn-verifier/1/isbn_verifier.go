package isbnverifier

import (
	"strings"
)

func IsValidISBN(isbn string) bool {
	sum := 0
	ib := strings.ReplaceAll(isbn, "-", "")

	if len(ib) != 10 {
		return false
	}

	for idx:=0; idx < len(ib); idx++ {
		if ib[idx] == 'X' && idx == len(ib)-1{
			sum += 10 
		} else if ib[idx] < '0' || ib[idx] > '9' {
			return false
		} else {
			sum += int(ib[idx] - '0') * (10 - idx)
		}
	}

	return sum % 11 == 0
}
