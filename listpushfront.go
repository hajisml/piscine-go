package piscine

func ListPushFront(l *List, data interface{}) *NodeL {
	n := &NodeL{Data: data}

	if l.Head == nil {
		l.Head = n
		l.Tail = n
		return n
	}
	n.Next = l.Head
	l.Head = n
	return n
}
