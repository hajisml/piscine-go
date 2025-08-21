package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	head := l
	length := 0

	for l != nil {
		l = l.Next
		length += 1
	}

	for i := 0; i < length; i++ {
		for j := 0; j < length; j++ {
			if l != nil && l.Next != nil {
				if l.Data > l.Next.Data {
					l.Data, l.Next.Data = l.Next.Data, l.Data
				}
				l = l.Next
			}
		}
		l = head
	}
	return l
}
