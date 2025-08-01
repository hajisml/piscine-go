package piscine

func StrRev(s string) string {
	str := []byte(s)

	for i, j := 0, len(str)-1; i <= j; {

		str[i], str[j] = str[j], str[i]
		i++
		j--
	}
	return string(str)
}
