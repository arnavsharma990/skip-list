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

const (
	defaultMaxLevel    = 16
	defaultProbability = 0.25
)

// Option configures a SkipList.
type Option func(*settings)

type settings struct {
	maxLevel    int
	probability float64
	seed        int64
}

// WithMaxLevel caps the tower height.
func WithMaxLevel(level int) Option {
	return func(s *settings) { s.maxLevel = level }
}

// WithProbability sets the promotion chance per level.
func WithProbability(p float64) Option {
	return func(s *settings) { s.probability = p }
}

// WithSeed makes level promotion deterministic.
func WithSeed(seed int64) Option {
	return func(s *settings) { s.seed = seed }
}

// SkipList is an ordered map backed by a probabilistic skip list.
type SkipList[K cmp.Ordered, V any] struct {
	head     *node[K, V]
	level    int
	length   int
	maxLevel int
	prob     float64
	rnd      *rand.Rand
}

// New returns an empty skip list.
func New[K cmp.Ordered, V any](opts ...Option) *SkipList[K, V] {
	cfg := settings{maxLevel: defaultMaxLevel, probability: defaultProbability, seed: 1}
	for _, opt := range opts {
		opt(&cfg)
	}
	return &SkipList[K, V]{
		head:     &node[K, V]{next: make([]*node[K, V], cfg.maxLevel)},
		level:    1,
		maxLevel: cfg.maxLevel,
		prob:     cfg.probability,
		rnd:      rand.New(rand.NewSource(cfg.seed)),
	}
}

// findPrev returns, for every level, the last node whose key is < key.
func (s *SkipList[K, V]) findPrev(key K) []*node[K, V] {
	prev := make([]*node[K, V], s.maxLevel)
	x := s.head
	for i := s.level - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
		prev[i] = x
	}
	for i := s.level; i < s.maxLevel; i++ {
		prev[i] = s.head
	}
	return prev
}

