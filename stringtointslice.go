package piscine

func StringToIntSlice(str string) []int {
	strSlice := []int(nil)
	if str == "" {
		return strSlice
	}

	for _, letter := range str {
		strSlice = append(strSlice, int(letter))
	}

	return strSlice
}
