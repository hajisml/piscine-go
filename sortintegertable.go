package piscine

func SortIntegerTable(table []int) {
	for range table {
		for i, n := range table {
			if i != (len(table)-1) && n > table[i+1] {
				table[i], table[i+1] = table[i+1], table[i]
			}
		}
	}
}
