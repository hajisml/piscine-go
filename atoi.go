package piscine

func Atoi(s string) int {
	if len(s) == 0 {
		return 0
	}
	neg := false
	if s[0] == '-' || s[0] == '+' {
		if s[0] == '-' {
			neg = true
		}
		s = s[1:]
	}

	sLen := len(s)
	if 0 < sLen && sLen <= 19 {

		if len(s) < 1 {
			return 0
		}

		n := 0
		for _, ch := range []byte(s) {
			ch -= '0'
			if ch > 9 {
				return 0
			}
			n = n*10 + int(ch)
		}
		if neg {
			return -n
		}
		return n
	}
	return 0
}
