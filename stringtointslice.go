package piscine

func StringToIntSlice(str string) []int {
	strSlice := []int{}

	for _, letter := range str {
		strSlice = append(strSlice, int(letter))
	}

	return strSlice
}
