package piscine

func Split(s, sep string) []string {
	if s == "" {
		return []string(nil)
	}
	splitStr := []string{}

	start := 0
	for len(sep) <= len(s) {
		i := Index(s, sep)
		if i >= 0 {
			splitStr = append(splitStr, string(s[:i]))
		} else if i == -1 {
			splitStr = append(splitStr, s)
			break
		}
		start = i + len(sep)
		s = s[start:]
	}

	return splitStr
}
