package piscine

func TrimAtoi(s string) int {
	if s == "" {
		return 0
	}
	isNeg := false
	rNum := []rune{}
	num := 0

	for _, n := range s {
		if n == '-' || n == '+' || (n >= '0' && n <= '9') {
			rNum = append(rNum, n)
		}
	}
	if len(rNum) == 0 {
		return 0
	}
	if rNum[0] == '-' || rNum[0] == '+' {
		if rNum[0] == '-' {
			isNeg = true
		}
		rNum = rNum[1:]
	}

	for _, n := range rNum {
		if n >= '0' && n <= '9' {
			num = num*10 + int(n-'0')
		}
	}

	if isNeg {
		return -num
	}
	return num
}
