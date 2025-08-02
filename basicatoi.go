package piscine

func BasicAtoi(s string) int {
	sLen := len(s)
	if (0 < sLen && sLen < 10) ||
		(0 < sLen && sLen < 19) {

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
		return n
	}
	return 0
}
