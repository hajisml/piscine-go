package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	for i := 0; i < pos; i++ {
		if l.Next != nil {
			l = l.Next
			continue
		}
		return nil
	}
	return l
}
