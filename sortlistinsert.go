package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	insertN := &NodeI{Data: data_ref}

	if l == nil {
		return insertN
	}

	head := l
	for head.Next != nil {
		head = head.Next
	}
	head.Next = insertN

	return ListSort(l)
}
