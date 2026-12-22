package messagepack

import (
	"bytes"
	"io"
)

const (
	readerKindGeneric uint8 = iota
	readerKindBytesReader
	readerKindBytesBuffer
)

// newReaderState allocates detached state for a Reader to initialize.
func newReaderState() (out *readerState) {
	var s readerState
	s.resetDefaults()
	return &s
}

// readerState keeps initialized Reader copies on the same input and failure boundary.
type readerState struct {
	reader  io.Reader
	err     error
	eof     bool
	tag     byte
	hasTag  bool
	kind    uint8
	limits  ReaderLimits
	buffer  []byte
	scratch [16]byte
}

func (s *readerState) resetDefaults() {
	s.limits = defaultReaderLimits
}

func (s *readerState) remainingBytes() (remaining uint64, known bool) {
	if s.kind == readerKindBytesReader {
		if br, ok := s.reader.(*bytes.Reader); ok {
			return uint64(br.Len()), true
		}
	} else if bb, ok := s.reader.(*bytes.Buffer); ok {
		return uint64(bb.Len()), true
	}

	return 0, false
}

func readerKind(src io.Reader) (kind uint8) {
	switch value := src.(type) {
	case *bytes.Reader:
		if value != nil {
			return readerKindBytesReader
		}
	case *bytes.Buffer:
		if value != nil {
			return readerKindBytesBuffer
		}
	}
	return readerKindGeneric
}
