package slice

import (
	"errors"
)

var ErrOutOfRange = errors.New("index out of bounds")

// Slice is a dymanic array with extended features
type Slice[T any] struct {
	// assume this is a static C-style underlying array where you can't call append() and cap(),
	// but can only operate on indexes and len()
	arr  []T
	last int // last index
}

func New[T any](items ...T) *Slice[T] {
	return newWithCopy(nil, items...)
}

func (s *Slice[T]) Len() int {
	return s.last + 1
}

func (s *Slice[T]) Cap() int {
	return len(s.arr)
}

func (s *Slice[T]) Get(index int) (T, error) {
	if index < 0 || index > s.last {
		var res T
		return res, ErrOutOfRange
	}
	return s.arr[index], nil
}

func (s *Slice[T]) MustGet(index int) T {
	res, err := s.Get(index)
	if err != nil {
		panic(err)
	}
	return res
}

func (s *Slice[T]) Set(index int, value T) error {
	if index < 0 || index > s.last {
		return ErrOutOfRange
	}
	s.arr[index] = value
	return nil
}

func (s *Slice[T]) MustSet(index int, value T) {
	if err := s.Set(index, value); err != nil {
		panic(err)
	}
}

// N - slice length, M - number of items
// O(M) when resize is unnecessary, otherwise O(N+M)
func (s *Slice[T]) PushBack(items ...T) {
	remaining := s.Cap() - s.last - 1
	if len(items) > remaining {
		// skip uninitialized values when passing the slice
		n := newWithCopy(s.arr[:s.last+1], items...)
		s.arr = n.arr
		s.last = n.last
		return
	}

	for _, v := range items {
		s.last++
		s.arr[s.last] = v
	}
}

// N - slice length, M - number of items
// O(N+M) in any case
func (s *Slice[T]) PushFront(items ...T) {
	remaining := s.Cap() - s.last - 1
	if len(items) > remaining {
		n := newWithCopy(items, s.arr[:s.last+1]...)
		s.arr = n.arr
		s.last = n.last
		return
	}

	// TODO: O(N+M) in any case => try benchmarking w/ and w/o the snippet below
	shift := len(items)
	for i := s.last; i >= 0; i-- {
		s.arr[i+shift] = s.arr[i]
	}

	s.last += shift
	copy(s.arr, items)
}

// Pop deletes one element, returning it and rearranging the array
// N - slice length, i - index => O(N-i)
func (s *Slice[T]) Pop(index int) (T, error) {
	res, err := s.Get(index)
	if err != nil {
		return res, err
	}

	for i := index; i < s.last; i++ {
		s.arr[i] = s.arr[i+1]
	}

	s.last--
	return res, nil
}

func (s *Slice[T]) MustPop(index int) T {
	res, err := s.Pop(index)
	if err != nil {
		panic(err)
	}
	return res
}

// ToSlice creates a new standard Go slice, using the existing elements
// O(N) in any case
func (s *Slice[T]) ToSlice() []T {
	res := make([]T, s.last+1)
	copy(res, s.arr)
	return res
}

func (s *Slice[T]) Copy() *Slice[T] {
	arr := make([]T, s.Cap())
	copy(arr, s.arr)
	return &Slice[T]{
		arr:  arr,
		last: s.last,
	}
}

func newWithCopy[T any](source []T, items ...T) *Slice[T] {
	arr := make([]T, optimalCap(len(source), len(items)))
	copy(arr, source)
	last := len(source) - 1

	for _, v := range items {
		last++
		arr[last] = v
	}

	return &Slice[T]{
		arr:  arr,
		last: last,
	}
}

func optimalCap(srcLen, itemsLen int) int {
	if srcLen+itemsLen == 0 {
		return 0
	}
	res := 1
	for res <= (srcLen + itemsLen) {
		res *= 2
	}
	return res
}
