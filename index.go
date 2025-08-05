package piscine

func Index(s string, toFind string) int {
	if len(s) == 0 || len(toFind) == 0 {
		return 0
	}

	for index := range s {
		if len(s[index:]) >= len(toFind) {
			if s[index:index+len(toFind)] == toFind {
				return index
			}
		}
	}
	return -1
}
