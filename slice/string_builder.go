package slice

// StringBuilder uses the underlying Slice type as buffer.
//
// It accepts []byte instead of string arguments in order to reduce string-byte type conversions
// on the provider side (e.g. consumer does string(byteArr) to pass to the builder, which converts
// to []byte(arg) on the provider again)
type StringBuilder struct {
	buf *Slice[byte]
}

func NewSliceStringBuilder(initial []byte) *StringBuilder {
	buf := New(initial...)
	return &StringBuilder{
		buf: buf,
	}
}

func (s *StringBuilder) Push(str []byte) {
	s.buf.PushBack(str...)
}

func (s *StringBuilder) PushString(str string) {
	for i := range str {
		s.buf.PushBack(str[i])
	}
}

func (s *StringBuilder) Cap() int {
	return s.buf.Cap()
}

// Bytes makes a copy instead of returning the original slice
func (s *StringBuilder) Bytes() []byte {
	return s.buf.ToSlice()
}

func (s *StringBuilder) String() string {
	// inefficient; this is how Go native builder does it:
	// return unsafe.String(unsafe.SliceData(b.buf), len(b.buf))
	return string(s.buf.arr[:s.buf.Len()])
}
