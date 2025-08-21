package piscine

func ListLast(l *List) any { // go 1.24 can modernize interface{} with any
	if l.Head == nil {
		return nil
	}
	return l.Tail.Data
}
