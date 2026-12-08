package luhn

import (
	"regexp"
	"strings"
)

func Valid(id string) bool {
	fid := strings.ReplaceAll(id, " ", "")
	if len(fid) <= 1 {
		return false
	}
	re := regexp.MustCompile("^[0-9]+$")
	if !re.MatchString(fid) {
		return false
	}
	
	sum := 0
	toggle := false
	
	for i := len(fid) - 1; i >= 0; i-- {
	    k := int(fid[i] - '0')
	
	    if toggle {
	        k *= 2
	        if k > 9 {
	            k -= 9
	        }
	    }
	
	    sum += k
	    toggle = !toggle
	}

	if sum % 10 == 0 {
		return true
	}
	return false
}

