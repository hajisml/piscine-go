package piscine

func IsNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, letter := range s {
		switch {
		case letter < '0', letter > '9':
			return false
		}
	}
	return true
}
