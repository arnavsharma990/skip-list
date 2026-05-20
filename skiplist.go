// Package skiplist implements an ordered map as a probabilistic skip list.
package skiplist

import (
	"cmp"
	"math/rand"
)

// node holds one entry and its tower of forward links. next[0] is the level-0
// successor, next[i] skips over 2^i-ish entries on average.
type node[K cmp.Ordered, V any] struct {
	key   K
	value V
	next  []*node[K, V]
}

