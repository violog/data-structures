package slice_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/violog/data-structures/slice"
)

func TestStringBuilder(t *testing.T) {
	type builderTestCase struct {
		initial  []byte
		strings  []string
		capacity int
	}

	cases := []builderTestCase{
		{
			initial:  nil,
			strings:  nil,
			capacity: 0,
		},
		{
			initial:  []byte("lorem ipsum"),
			strings:  nil,
			capacity: 16,
		},
		{
			initial:  nil,
			strings:  []string{"lorem", " ", "ipsum", ""},
			capacity: 16,
		},
		{
			initial:  []byte("lorem"),
			strings:  []string{"i", "p", "su", "m"},
			capacity: 16,
		},
		{
			initial:  []byte("a"),
			strings:  []string{"", "", ""},
			capacity: 2,
		},
	}

	for _, tc := range cases {
		merged := append([]string{string(tc.initial)}, tc.strings...)
		exp := strings.Join(merged, "")

		b := slice.NewSliceStringBuilder(tc.initial)
		for _, str := range tc.strings {
			b.PushString(str)
		}

		assert.Equal(t, tc.capacity, b.Cap())
		assert.Equal(t, exp, b.String())
	}
}
