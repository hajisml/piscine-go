package piscine

func ReverseMenuIndex(menu []string) []string {
	reverseMenu := make([]string, len(menu))

	i := 0
	for j := len(menu) - 1; j >= 0; j-- {
		reverseMenu[i] = menu[j]
		i++
	}
	return reverseMenu
}
