package piscine

func IsPrintable(s string) bool {
	if s == "" {
		return false
	}
	for _, letter := range s {
		switch {
		case letter < ' ':
			return false
		}
	}
	return true
}
