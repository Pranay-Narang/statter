package monitoring

import "sync"

// CircularBuffer is a thread-safe fixed-size circular buffer
type CircularBuffer struct {
	data     []interface{}
	capacity int
	head     int
	size     int
	mu       sync.RWMutex
}

// NewCircularBuffer creates a new circular buffer with the given capacity
func NewCircularBuffer(capacity int) *CircularBuffer {
	return &CircularBuffer{
		data:     make([]interface{}, capacity),
		capacity: capacity,
		head:     0,
		size:     0,
	}
}

// Push adds an item to the buffer, overwriting the oldest item if full
func (cb *CircularBuffer) Push(item interface{}) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.data[cb.head] = item
	cb.head = (cb.head + 1) % cb.capacity

	if cb.size < cb.capacity {
		cb.size++
	}
}

// GetAll returns all items in the buffer in chronological order (oldest first)
func (cb *CircularBuffer) GetAll() []interface{} {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	if cb.size == 0 {
		return []interface{}{}
	}

	result := make([]interface{}, cb.size)

	// If buffer isn't full, start from index 0
	if cb.size < cb.capacity {
		for i := 0; i < cb.size; i++ {
			result[i] = cb.data[i]
		}
		return result
	}

	// If buffer is full, start from head (oldest item)
	for i := 0; i < cb.size; i++ {
		idx := (cb.head + i) % cb.capacity
		result[i] = cb.data[idx]
	}

	return result
}

// GetLatest returns the most recently added item, or nil if buffer is empty
func (cb *CircularBuffer) GetLatest() interface{} {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	if cb.size == 0 {
		return nil
	}

	// Latest item is one position before head
	latestIdx := (cb.head - 1 + cb.capacity) % cb.capacity
	return cb.data[latestIdx]
}

// Size returns the current number of items in the buffer
func (cb *CircularBuffer) Size() int {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.size
}

// Clear removes all items from the buffer
func (cb *CircularBuffer) Clear() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.head = 0
	cb.size = 0
	cb.data = make([]interface{}, cb.capacity)
}
