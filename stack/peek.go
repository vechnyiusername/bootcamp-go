package stack

func (s *Stack) Peek() interface{} {
	if s.Len() < 1 {
		return nil
	}
	return s.data[s.Len()-1]
}
