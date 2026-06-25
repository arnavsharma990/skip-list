# skip-list

A generic ordered map for Go backed by a probabilistic skip list.

Expected O(log n) search, insertion and deletion; O(n) ordered iteration.
Keys only need `cmp.Ordered`, values are arbitrary.

## Usage

```go
s := skiplist.New[string, int]()
s.Put("delta", 4)
s.Put("alpha", 1)

value, ok := s.Get("delta") // 4, true
```

## Layout

- `skiplist.go` - implementation
- `skiplist_test.go` - tests and benchmarks

## Complexity

| Operation | Expected |
| --- | --- |
| Get / Put / Delete / Contains | O(log n) |
| Iterator / Range | O(n) |

Tower height is capped at `WithMaxLevel` (16 by default) and promotion uses
`WithProbability` (0.25 by default), so the expected number of comparisons per
level stays constant.
