package concurrent

import "sync"

type entry struct {
	v    any
	next *entry
}

type Queue struct {
	mu   sync.Mutex
	next *entry
	last *entry
}

func (q *Queue) Empty() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.next == nil
}

func (q *Queue) Push(v any) {
	p := &entry{v: v}

	q.mu.Lock()
	defer q.mu.Unlock()

	if q.last == nil {
		q.next = p
		q.last = p
	} else {
		q.last.next = p
		q.last = p
	}
}

func (q *Queue) Pop() (any, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if p := q.next; p != nil {
		if next := p.next; next == nil {
			// emptied
			q.next = nil
			q.last = nil
		} else {
			// shift
			q.next = next
		}

		return p.v, true
	}

	return nil, false
}
