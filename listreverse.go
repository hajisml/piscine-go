package piscine

func ListReverse(l *List) {
	head := l.Head
	var prev, next *NodeL

	for head != nil {
		next = head.Next
		head.Next = prev
		prev = head
		head = next
	}
	l.Tail = head
	l.Head = prev
}
