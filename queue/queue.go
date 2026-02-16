package queue

type Queue struct {
	data []interface{}
}

func NewQueue() *Queue {
	return &Queue{data: make([]interface{}, 0)}
}

func (q *Queue) Push(v interface{}) {
	q.data = append(q.data, v)
}

func (q *Queue) Pop() interface{} {
	if len(q.data) < 1 {
		return nil
	}
	val := q.data[0]
	q.data = q.data[1:]
	return val
}
