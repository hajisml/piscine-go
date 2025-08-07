package piscine

func SplitWhiteSpaces(s string) []string {
	if s == "" {
		return []string(nil)
	}

	splitStr := []string{}

	start := 0
	for i, delimiter := range s {
		if i < len(s) && delimiter == ' ' || delimiter == '\t' || delimiter == '\n' {
			if s[i-1] == ' ' || s[i-1] == '\t' || s[i-1] == '\n' {
				start = i + 1
				continue
			}
			splitStr = append(splitStr, s[start:i])
			start = i + 1
		}
	}
	splitStr = append(splitStr, s[start:])

	return splitStr
}
