package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	for range pos {
		if l.Next != nil {
			l = l.Next
			continue
		}
		return nil
	}
	return l
}
