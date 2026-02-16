package queue

func (q *Queue) Peek() interface{} {
	if q.Len() < 1 {
		return nil
	}
	return q.data[0]
}
