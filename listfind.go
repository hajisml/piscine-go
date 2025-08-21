package piscine

func CompStr(a, b interface{}) bool {
	return a == b
}

func ListFind(l *List, ref interface{}, comp func(a, b interface{}) bool) *interface{} {
	head := l.Head
	var match *interface{}
	for l.Head != nil {
		if comp(l.Head.Data, ref) {
			match = &l.Head.Data
			break
		}
		l.Head = l.Head.Next
	}
	l.Head = head
	return match
}
