package dnscache

import "time"

// expiry is the cache key and when it expires, the records themselves live in the cache map.
type expiry struct {
	host    string
	expired time.Time
}

// expiryheap is a min-heap on expired, the root is the key that expires soonest.
type expiryheap []expiry

func (t expiryheap) Len() int           { return len(t) }
func (t expiryheap) Less(i, j int) bool { return t[i].expired.Before(t[j].expired) }
func (t expiryheap) Swap(i, j int)      { t[i], t[j] = t[j], t[i] }
func (t *expiryheap) Push(x any)        { *t = append(*t, x.(expiry)) }
func (t *expiryheap) Pop() any {
	old := *t
	n := len(old)
	x := old[n-1]
	*t = old[:n-1]
	return x
}
