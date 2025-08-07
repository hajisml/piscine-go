package piscine

func Split(s, sep string) []string {
	if s == "" {
		return []string(nil)
	}
	sChangeable := []rune(s)
	splitStr := []string{}

	start := 0
	for len(sep) <= len(sChangeable) {
		i := Index(s[start:], sep)
		splitStr = append(splitStr, string(sChangeable[:i]))
		start = i + len(sep)
		sChangeable = sChangeable[start:]
	}

	return splitStr
}
