package piscine

func Join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	sepStr := ""
	for i, str := range strs {
		if i != len(strs)-1 {
			sepStr += str + sep
			continue
		}
		sepStr += str
	}
	return sepStr
}
