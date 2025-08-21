package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	if l == nil {
		return &NodeI{Data: data_ref}
	}

	length := 0
	head := l

	for l != nil {
		l = l.Next
		length++
	}
	l = head

	for i := 0; i < length; i++ {
		if l.Data <= data_ref && l.Next.Data >= data_ref {
			insertN := &NodeI{Data: data_ref, Next: l.Next}
			l.Next = insertN
			break
		}
		l = l.Next
	}
	l = head
	return l
}
