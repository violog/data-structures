package slice_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/violog/data-structures/slice"
)

type testCase struct {
	initial  *slice.Slice[int]
	length   int
	capacity int
	index    int
	value    int

	indexErr error

	appending     []int
	capacityAfter int
	afterPop      []int
}

var defaultCases = []testCase{
	{
		initial:       makeDefaultSlice(),
		length:        5,
		capacity:      8,
		afterPop:      []int{3, 9, 0, 9},
		index:         3,
		value:         -5,
		appending:     []int{1, 1},
		capacityAfter: 8,
	},
	{
		initial:       makeEmptySlice(),
		length:        0,
		capacity:      0,
		afterPop:      nil,
		index:         0,
		indexErr:      slice.ErrOutOfRange,
		appending:     []int{1, 2, 3},
		capacityAfter: 4,
	},
	{
		initial:       slice.New(999),
		length:        1,
		capacity:      2,
		afterPop:      []int{},
		index:         0,
		value:         999,
		appending:     []int{},
		capacityAfter: 2,
	},
}

func TestNew(t *testing.T) {
	for i, tc := range defaultCases {
		assert.Equal(t, tc.length, tc.initial.Len(), "case %d: Len()", i)
		assert.Equal(t, tc.length, len(tc.initial.ToSlice()), "case %d: ToSlice() length", i)
		assert.Equal(t, tc.capacity, tc.initial.Cap(), "case %d: Cap()", i)
	}
}

func TestGet(t *testing.T) {
	cases := append(defaultCases, []testCase{
		{
			initial:  makeDefaultSlice(),
			index:    -1,
			indexErr: slice.ErrOutOfRange,
		},
		{
			initial:  makeDefaultSlice(),
			index:    5,
			indexErr: slice.ErrOutOfRange,
		},
	}...)

	for i, tc := range cases {
		value, err := tc.initial.Copy().Get(tc.index)
		assert.Equal(t, tc.value, value, "case %d: Get(%d) value", i, tc.index)
		assert.ErrorIs(t, err, tc.indexErr)
	}
}

func TestSet(t *testing.T) {
	cases := append(defaultCases, []testCase{
		{
			initial:  makeDefaultSlice(),
			index:    -1,
			indexErr: slice.ErrOutOfRange,
		},
		{
			initial:  makeDefaultSlice(),
			index:    5,
			indexErr: slice.ErrOutOfRange,
		},
	}...)

	for i, tc := range cases {
		s := tc.initial.Copy()
		err := s.Set(tc.index, tc.value)
		assert.ErrorIs(t, err, tc.indexErr)
		if tc.indexErr == nil {
			value, err := s.Get(tc.index)
			assert.NoError(t, err)
			assert.Equal(t, tc.value, value, "case %d: Set(%d) value", i, tc.index)
		}
	}
}

func TestPushBack(t *testing.T) {
	cases := append(defaultCases, []testCase{
		{
			initial:       makeDefaultSlice(),
			appending:     []int{4},
			capacityAfter: 8,
		},
		{
			initial:       slice.New(4, 5),
			appending:     makeDefaultSlice().ToSlice(),
			capacityAfter: 8,
		},
	}...)

	for i, tc := range cases {
		s := tc.initial.Copy()
		expected := append(s.ToSlice(), tc.appending...)

		s.PushBack(tc.appending...)
		assert.Equal(t, expected, s.ToSlice(), "case %d: PushBack() contents", i)
		assert.Equal(t, len(expected), s.Len(), "case %d: PushBack() length", i)
		assert.Equal(t, tc.capacityAfter, s.Cap(), "case %d: PushBack() capacity", i)
	}
}

func TestPushFront(t *testing.T) {
	cases := append(defaultCases, []testCase{
		{
			initial:       makeDefaultSlice(),
			appending:     []int{7},
			capacityAfter: 8,
		},
		{
			initial:       slice.New(4, 5),
			appending:     makeDefaultSlice().ToSlice(),
			capacityAfter: 8,
		},
	}...)

	for i, tc := range cases {
		s := tc.initial.Copy()
		expected := append(tc.appending, s.ToSlice()...)

		s.PushFront(tc.appending...)
		assert.Equal(t, expected, s.ToSlice(), "case %d: PushFront() contents", i)
		assert.Equal(t, len(expected), s.Len(), "case %d: PushFront() length", i)
		assert.Equal(t, tc.capacityAfter, s.Cap(), "case %d: PushFront() capacity", i)
	}
}

func TestPop(t *testing.T) {
	cases := append(defaultCases, []testCase{
		{
			initial:  makeDefaultSlice(),
			index:    -1,
			indexErr: slice.ErrOutOfRange,
		},
		{
			initial:  makeDefaultSlice(),
			index:    5,
			indexErr: slice.ErrOutOfRange,
		},
	}...)

	for i, tc := range cases {
		s := tc.initial.Copy()
		value, err := s.Pop(tc.index)
		assert.Equal(t, tc.value, value, "case %d: Pop(%d) value", i, tc.index)
		assert.ErrorIs(t, err, tc.indexErr)
		if tc.indexErr == nil {
			assert.Equal(t, tc.afterPop, s.ToSlice(), "case %d: Pop() contents", i)
			assert.Equal(t, tc.length-1, s.Len(), "case %d: Pop() length", i)
			assert.Equal(t, tc.capacity, s.Cap(), "case %d: Pop() capacity", i)
		}
	}
}

func TestMustMethods(t *testing.T) {
	s := makeDefaultSlice().Copy()
	assert.NotPanics(t, func() { _ = s.MustGet(0) })
	assert.NotPanics(t, func() { s.MustSet(0, 11) })
	assert.NotPanics(t, func() { _ = s.MustPop(0) })

	assert.Panics(t, func() { _ = s.MustGet(999) })
	assert.Panics(t, func() { s.MustSet(999, 1) })
	assert.Panics(t, func() { _ = s.MustPop(999) })
}

func TestCopy(t *testing.T) {
	original := makeDefaultSlice()
	clone := original.Copy()
	assert.Equal(t, original.ToSlice(), clone.ToSlice(), "Copy() contents")
	assert.Equal(t, original.Cap(), clone.Cap(), "Copy() capacity")

	clone.MustSet(0, 111)
	assert.NotEqual(t, original.ToSlice(), clone.ToSlice())
}

func makeDefaultSlice() *slice.Slice[int] {
	return slice.New(3, 9, 0, -5, 9)
}

func makeEmptySlice() *slice.Slice[int] {
	return slice.New[int]()
}
