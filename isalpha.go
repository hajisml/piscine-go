package piscine

func IsAlpha(s string) bool {
	if s == "" {
		return false
	}
	for _, letter := range s {
		switch {
		case letter < '0', letter > '9' && letter < 'A', letter > 'Z' && letter < 'a', letter > 'z':
			return false
		}
	}
	return true
}
