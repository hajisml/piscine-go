package piscine

func ToLower(s string) string {
	if s == "" {
		return ""
	}
	sUpper := ""

	for _, letter := range s {
		if letter >= 'A' && letter <= 'Z' {
			sUpper += string(letter - 'A' + 'a')
		} else {
			sUpper += string(letter)
		}
	}
	return sUpper
}
