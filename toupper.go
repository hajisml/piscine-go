package piscine

func ToUpper(s string) string {
	if s == "" {
		return ""
	}
	sUpper := ""

	for _, letter := range s {
		if letter >= 'a' && letter <= 'z' {
			sUpper += string(letter - 'a' + 'A')
		} else {
			sUpper += string(letter)
		}
	}
	return sUpper
}
