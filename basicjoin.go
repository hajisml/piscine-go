package piscine

func BasicJoin(elems []string) string {
	if len(elems) == 0 {
		return ""
	}
	concatStr := ""
	for _, str := range elems {
		concatStr += str
	}
	return concatStr
}
