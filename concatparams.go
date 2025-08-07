package piscine

func ConcatParams(args []string) string {
	if len(args) == 0 || args == nil {
		return ""
	}

	paramStr := ""

	for i, arg := range args {
		if i != len(args)-1 {
			paramStr += arg + "\n"
			continue
		}
		paramStr += arg
	}
	return paramStr
}
