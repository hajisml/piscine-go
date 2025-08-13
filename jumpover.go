package piscine

func JumpOver(str string) string {
	if len(str) < 3 {
		return "\n"
	}
	jumpStr := ""

	counter := 1

	for _, v := range str {
		if counter != 3 {
			counter++
			continue
		}
		jumpStr += string(v)
		counter = 1
	}
	jumpStr += "\n"
	return jumpStr
}
