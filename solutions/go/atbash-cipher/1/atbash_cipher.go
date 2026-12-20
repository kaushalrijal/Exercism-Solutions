package atbashcipher

import "strings"

func Atbash(s string) string {
	ciphered := ""
	count := 0

	s = strings.ToLower(s)

	for _, ch := range s {
		if ch >= 'a' && ch <= 'z' {
			ciphered += string('z' - (ch - 'a'))
			count++
		} else if ch >= '0' && ch <= '9' {
			ciphered += string(ch)
			count++
		} else {
			continue
		}

		if count%5 == 0 {
			ciphered += " "
		}
	}

	if len(ciphered) > 0 && ciphered[len(ciphered)-1] == ' ' {
		ciphered = ciphered[:len(ciphered)-1]
	}

	return ciphered
}