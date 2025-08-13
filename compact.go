package piscine

func Compact(ptr *[]string) int {
	zerod := 0
	compacted := []string{}

	for _, v := range *ptr {
		if v == "" {
			zerod++
			continue
		}
		compacted = append(compacted, v)
	}

	*ptr = compacted

	return zerod
}
