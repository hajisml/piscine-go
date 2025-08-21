package piscine

func ListRemoveIf(l *List, data_ref interface{}) {
	head := l.Head
	var next, prev *NodeL
	start := true

	for l.Head != nil {
		next = l.Head.Next
		if start {
			if l.Head.Data == data_ref {
				head = l.Head.Next
				l.Head = l.Head.Next
				continue
			}
		}
		start = false
		if l.Head.Data == data_ref {
			l.Head.Next = nil
			if prev != nil {
				prev.Next = next
			}
		}
		if l.Head.Data != data_ref {
			prev = l.Head
		}
		l.Head = next
	}
	l.Head = head
}
