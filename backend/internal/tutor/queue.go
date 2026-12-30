package tutor

import (
	"context"
	"sync"
)

// queue lets one generation run at a time, in order of arrival.
type queue struct {
	mu      sync.Mutex
	running bool
	waiting []*waiter
	limit   int
}

type waiter struct {
	moved chan struct{} // signals a new position, with a buffer of one
	ready chan struct{} // closed when it is this waiter's turn
}

// acquire waits for its turn. It calls onPosition with 1 for the next in line. The caller must call release after a nil error.
func (q *queue) acquire(ctx context.Context, onPosition func(int) error) error {
	q.mu.Lock()
	if !q.running {
		q.running = true
		q.mu.Unlock()
		return nil
	}
	if len(q.waiting) >= q.limit {
		q.mu.Unlock()
		return ErrBusy
	}
	w := &waiter{moved: make(chan struct{}, 1), ready: make(chan struct{})}
	q.waiting = append(q.waiting, w)
	q.mu.Unlock()

	for {
		if position := q.position(w); position > 0 && onPosition != nil {
			if err := onPosition(position); err != nil {
				q.leave(w)
				return err
			}
		}
		select {
		case <-w.ready:
			return nil
		case <-w.moved:
		case <-ctx.Done():
			q.leave(w)
			return ctx.Err()
		}
	}
}

func (q *queue) position(w *waiter) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, other := range q.waiting {
		if other == w {
			return i + 1
		}
	}
	return 0
}

// leave removes a waiter that gave up. If its turn came at the same moment, the turn passes on.
func (q *queue) leave(w *waiter) {
	q.mu.Lock()
	for i, other := range q.waiting {
		if other == w {
			q.waiting = append(q.waiting[:i], q.waiting[i+1:]...)
			q.notify()
			q.mu.Unlock()
			return
		}
	}
	q.mu.Unlock()
	q.release()
}

func (q *queue) release() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.waiting) == 0 {
		q.running = false
		return
	}
	next := q.waiting[0]
	q.waiting = q.waiting[1:]
	close(next.ready)
	q.notify()
}

func (q *queue) notify() {
	for _, w := range q.waiting {
		select {
		case w.moved <- struct{}{}:
		default:
		}
	}
}

// length counts the running generation and those that wait.
func (q *queue) length() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.running {
		return 0
	}
	return len(q.waiting) + 1
}

// tryAcquire takes the turn only if nothing runs or waits.
func (q *queue) tryAcquire() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.running {
		return false
	}
	q.running = true
	return true
}
