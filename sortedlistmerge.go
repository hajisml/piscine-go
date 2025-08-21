package piscine

func ListMergeI(n1, n2 *NodeI) {
	if n1 == nil {
		n1 = n2
		return
	}

	for {
		if n1.Next == nil {
			n1.Next = n2
			return
		}
		n1 = n1.Next
	}
}

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	ListMergeI(n1, n2)
	ListSort(n1)
	return n1
}
