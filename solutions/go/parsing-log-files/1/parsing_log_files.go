package parsinglogfiles

import "regexp"

func IsValidLine(text string) bool {
	reg := `^\[(TRC|DBG|INF|WRN|ERR|FTL)\]`
	re := regexp.MustCompile(reg)
	return re.MatchString(text)
}

func SplitLogLine(text string) []string {
	re := regexp.MustCompile(`<[-~*=]*>`)
	return re.Split(text, -1)
}

func CountQuotedPasswords(lines []string) int {
	re := regexp.MustCompile(`(?i)"[^"]*password[^"]*"`)

    count := 0

    for _, line := range lines {
        if re.MatchString(line) {
            count++
        }
    }

    return count
}

func RemoveEndOfLineText(text string) string {
	re := regexp.MustCompile(`end-of-line\d+`)
    return re.ReplaceAllString(text, "")
}

func TagWithUserName(lines []string) []string {
	re := regexp.MustCompile(`User\s+(\w+)`)

    result := make([]string, len(lines))

    for i, line := range lines {
        match := re.FindStringSubmatch(line)

        if match != nil {
            result[i] = "[USR] " + match[1] + " " + line
        } else {
            result[i] = line
        }
    }

    return result
}
