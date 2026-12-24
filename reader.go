package messagepack

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
)

const (
	shortSkipScratchSize = 16
	stringSlabSize       = 2048
	stringSlabMaxItem    = 512
	stringSlabBatch      = 64
	stringMapSlabSize    = 1024
	stringMapSlabBatch   = 32
)

// NewReader attaches a Reader to src without read-ahead or taking ownership.
// A nil interface leaves it unattached; finite default limits apply.
func NewReader(src io.Reader) (out *Reader) {
	var r Reader
	r.Reset(src)
	return &r
}

// Reader reads typed MessagePack values from a caller-owned reader.
// Its zero value is unattached. Initialized copies share input, limits, and failure state.
// Failures after I/O are terminal until Reset; shared instances require synchronization.
type Reader struct {
	state *readerState
}

// Reset attaches src and clears shared failure and EOF state while preserving limits.
// It never rewinds, drains, or closes a reader; callers supply a known boundary.
func (r *Reader) Reset(src io.Reader) {
	if r.state == nil {
		r.state = newReaderState()
	}

	var s = r.state
	s.reader = src
	s.kind = readerKind(src)
	s.err = nil
	s.eof = false
	s.hasTag = false
}

func (r *Reader) resetWithState(state *readerState, src io.Reader) {
	state.resetDefaults()
	r.state = state
	r.Reset(src)
}

// SetLimits atomically replaces limits without I/O or clearing a stored failure.
// Zero fields select defaults; invalid fields return ErrInvalidArgument unchanged.
func (r *Reader) SetLimits(limits ReaderLimits) (err error) {
	var normalized ReaderLimits
	if normalized, err = limits.normalized(); err != nil {
		return err
	}

	if r.state == nil {
		r.state = newReaderState()
	}

	r.state.limits = normalized
	return nil
}

// DecodeNil accepts only a nil value, preserving its distinction from empty payloads.
func (r *Reader) DecodeNil() (err error) {
	var tag byte
	if tag, err = r.readTag("decode nil"); err != nil {
		return err
	}

	if tag != 0xc0 {
		return r.fail(readTypeError(tag))
	}

	return nil
}

// DecodeBool accepts only a boolean; failures return false and may consume input.
func (r *Reader) DecodeBool() (value bool, err error) {
	var s = r.state
	if s != nil && s.err == nil && !s.eof && !s.hasTag && s.reader != nil {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok {
				var tag byte
				if tag, err = br.ReadByte(); err != nil {
					s.eof = true
					return false, r.fail(r.sourceError("decode bool", io.EOF))
				}

				if tag == 0xc2 {
					return false, nil
				}

				if tag == 0xc3 {
					return true, nil
				}

				return false, r.fail(readTypeError(tag))
			}
		} else if s.kind == readerKindBytesBuffer {
			if bb, ok := s.reader.(*bytes.Buffer); ok {
				var tag byte
				if tag, err = bb.ReadByte(); err != nil {
					s.eof = true
					return false, r.fail(r.sourceError("decode bool", io.EOF))
				}

				if tag == 0xc2 {
					return false, nil
				}

				if tag == 0xc3 {
					return true, nil
				}

				return false, r.fail(readTypeError(tag))
			}
		} else {
			var n int
			n, err = s.reader.Read(s.scratch[:1])
			if n == 1 && err == nil {
				var tag = s.scratch[0]
				if tag == 0xc2 {
					return false, nil
				}

				if tag == 0xc3 {
					return true, nil
				}

				return false, r.fail(readTypeError(tag))
			}

			if _, err = r.readFullContinue("decode bool", s.scratch[:1], false, n, err); err != nil {
				return false, r.fail(err)
			}

			var tag = s.scratch[0]
			if tag == 0xc2 {
				return false, nil
			}

			if tag == 0xc3 {
				return true, nil
			}

			return false, r.fail(readTypeError(tag))
		}
	}

	return r.decodeBoolSlow()
}

func (r *Reader) decodeBoolSlow() (value bool, err error) {
	var tag byte
	if tag, err = r.readTag("decode bool"); err != nil {
		return false, err
	}

	switch tag {
	case 0xc2:
		return false, nil
	case 0xc3:
		return true, nil
	default:
		return false, r.fail(readTypeError(tag))
	}
}

// DecodeInt64 accepts any integer encoding whose value fits int64.
// A failed operation returns zero and remains terminal until Reset.
func (r *Reader) DecodeInt64() (value int64, err error) {
	var s = r.state
	if s != nil && s.err == nil && !s.eof && !s.hasTag && s.reader != nil {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok {
				var tag byte
				if tag, err = br.ReadByte(); err != nil {
					s.eof = true
					return 0, r.fail(r.sourceError("decode int64", io.EOF))
				}

				if tag <= 0x7f {
					return int64(tag), nil
				}

				if tag >= 0xe0 {
					return int64(int8(tag)), nil
				}

				return r.decodeTaggedInt64BytesReader(br, tag)
			}
		} else if s.kind == readerKindBytesBuffer {
			if bb, ok := s.reader.(*bytes.Buffer); ok {
				var (
					raw  = bb.Bytes()
					step int
					fast bool
				)

				if value, step, fast = decodeInt64Fast(raw); fast {
					_ = bb.Next(step)
					return value, nil
				}
			}
		} else {
			var n int
			n, err = s.reader.Read(s.scratch[:1])
			if n == 1 && err == nil {
				var tag = s.scratch[0]
				if tag <= 0x7f {
					return int64(tag), nil
				}

				if tag >= 0xe0 {
					return int64(int8(tag)), nil
				}

				return r.decodeTaggedInt64(tag)
			}

			if _, err = r.readFullContinue("decode int64", s.scratch[:1], false, n, err); err != nil {
				return 0, r.fail(err)
			}

			var tag = s.scratch[0]
			if tag <= 0x7f {
				return int64(tag), nil
			}

			if tag >= 0xe0 {
				return int64(int8(tag)), nil
			}

			return r.decodeTaggedInt64(tag)
		}
	}

	return r.decodeInt64Slow()
}

func (r *Reader) decodeInt64Slow() (value int64, err error) {
	var tag byte
	if tag, err = r.readTag("decode int64"); err != nil {
		return 0, err
	}

	if tag <= 0x7f {
		return int64(tag), nil
	}

	if tag >= 0xe0 {
		return int64(int8(tag)), nil
	}

	return r.decodeTaggedInt64(tag)
}

func (r *Reader) decodeTaggedInt64BytesReader(br *bytes.Reader, tag byte) (value int64, err error) {
	var s = r.state
	switch tag {
	case 0xcc:
		if br.Len() >= 1 {
			var b byte
			b, _ = br.ReadByte()
			return int64(b), nil
		}
	case 0xcd:
		if br.Len() >= 2 {
			_, _ = br.Read(s.scratch[1:3])
			return int64(binary.BigEndian.Uint16(s.scratch[1:3])), nil
		}
	case 0xce:
		if br.Len() >= 4 {
			_, _ = br.Read(s.scratch[1:5])
			return int64(binary.BigEndian.Uint32(s.scratch[1:5])), nil
		}
	case 0xcf:
		if br.Len() >= 8 {
			_, _ = br.Read(s.scratch[1:9])
			var unsigned = binary.BigEndian.Uint64(s.scratch[1:9])
			if unsigned > math.MaxInt64 {
				return 0, r.fail(ErrOverflow)
			}

			return int64(unsigned), nil
		}
	case 0xd0:
		if br.Len() >= 1 {
			var b byte
			b, _ = br.ReadByte()
			return int64(int8(b)), nil
		}
	case 0xd1:
		if br.Len() >= 2 {
			_, _ = br.Read(s.scratch[1:3])
			return int64(int16(binary.BigEndian.Uint16(s.scratch[1:3]))), nil
		}
	case 0xd2:
		if br.Len() >= 4 {
			_, _ = br.Read(s.scratch[1:5])
			return int64(int32(binary.BigEndian.Uint32(s.scratch[1:5]))), nil
		}
	case 0xd3:
		if br.Len() >= 8 {
			_, _ = br.Read(s.scratch[1:9])
			return int64(binary.BigEndian.Uint64(s.scratch[1:9])), nil
		}
	default:
		return 0, r.fail(readTypeError(tag))
	}

	return r.decodeTaggedInt64(tag)
}

func (r *Reader) decodeTaggedInt64(tag byte) (value int64, err error) {
	switch tag {
	case 0xcc:
		if err = r.readScalarBody("decode int64", 2); err != nil {
			return 0, err
		}

		return int64(r.state.scratch[1]), nil
	case 0xcd:
		if err = r.readScalarBody("decode int64", 3); err != nil {
			return 0, err
		}

		return int64(binary.BigEndian.Uint16(r.state.scratch[1:3])), nil
	case 0xce:
		if err = r.readScalarBody("decode int64", 5); err != nil {
			return 0, err
		}

		return int64(binary.BigEndian.Uint32(r.state.scratch[1:5])), nil
	case 0xcf:
		if err = r.readScalarBody("decode int64", 9); err != nil {
			return 0, err
		}

		var unsigned = binary.BigEndian.Uint64(r.state.scratch[1:9])
		if unsigned > math.MaxInt64 {
			return 0, r.fail(ErrOverflow)
		}

		return int64(unsigned), nil
	case 0xd0:
		if err = r.readScalarBody("decode int64", 2); err != nil {
			return 0, err
		}

		return int64(int8(r.state.scratch[1])), nil
	case 0xd1:
		if err = r.readScalarBody("decode int64", 3); err != nil {
			return 0, err
		}

		return int64(int16(binary.BigEndian.Uint16(r.state.scratch[1:3]))), nil
	case 0xd2:
		if err = r.readScalarBody("decode int64", 5); err != nil {
			return 0, err
		}

		return int64(int32(binary.BigEndian.Uint32(r.state.scratch[1:5]))), nil
	case 0xd3:
		if err = r.readScalarBody("decode int64", 9); err != nil {
			return 0, err
		}

		return int64(binary.BigEndian.Uint64(r.state.scratch[1:9])), nil
	default:
		return 0, r.fail(readTypeError(tag))
	}
}

// DecodeUint64 accepts any nonnegative integer encoding whose value fits uint64.
// A failed operation returns zero and remains terminal until Reset.
func (r *Reader) DecodeUint64() (value uint64, err error) {
	var s = r.state
	if s != nil && s.err == nil && !s.eof && !s.hasTag && s.reader != nil {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok {
				var tag byte
				if tag, err = br.ReadByte(); err != nil {
					s.eof = true
					return 0, r.fail(r.sourceError("decode uint64", io.EOF))
				}

				if tag <= 0x7f {
					return uint64(tag), nil
				}

				if tag >= 0xe0 {
					return 0, r.fail(ErrOverflow)
				}

				return r.decodeTaggedUint64BytesReader(br, tag)
			}
		} else if s.kind == readerKindBytesBuffer {
			if bb, ok := s.reader.(*bytes.Buffer); ok {
				var (
					raw  = bb.Bytes()
					step int
					fast bool
				)

				if value, step, fast = decodeUint64Fast(raw); fast {
					_ = bb.Next(step)
					return value, nil
				}
			}
		} else {
			var n int
			n, err = s.reader.Read(s.scratch[:1])
			if n == 1 && err == nil {
				var tag = s.scratch[0]
				if tag <= 0x7f {
					return uint64(tag), nil
				}

				if tag >= 0xe0 {
					return 0, r.fail(ErrOverflow)
				}

				return r.decodeTaggedUint64(tag)
			}

			if _, err = r.readFullContinue("decode uint64", s.scratch[:1], false, n, err); err != nil {
				return 0, r.fail(err)
			}

			var tag = s.scratch[0]
			if tag <= 0x7f {
				return uint64(tag), nil
			}

			if tag >= 0xe0 {
				return 0, r.fail(ErrOverflow)
			}

			return r.decodeTaggedUint64(tag)
		}
	}

	return r.decodeUint64Slow()
}

func (r *Reader) decodeUint64Slow() (value uint64, err error) {
	var tag byte
	if tag, err = r.readTag("decode uint64"); err != nil {
		return 0, err
	}

	if tag <= 0x7f {
		return uint64(tag), nil
	}

	if tag >= 0xe0 {
		return 0, r.fail(ErrOverflow)
	}

	return r.decodeTaggedUint64(tag)
}

func (r *Reader) decodeTaggedUint64BytesReader(br *bytes.Reader, tag byte) (value uint64, err error) {
	var s = r.state
	switch tag {
	case 0xcc:
		if br.Len() >= 1 {
			var b byte
			b, _ = br.ReadByte()
			return uint64(b), nil
		}
	case 0xcd:
		if br.Len() >= 2 {
			_, _ = br.Read(s.scratch[1:3])
			return uint64(binary.BigEndian.Uint16(s.scratch[1:3])), nil
		}
	case 0xce:
		if br.Len() >= 4 {
			_, _ = br.Read(s.scratch[1:5])
			return uint64(binary.BigEndian.Uint32(s.scratch[1:5])), nil
		}
	case 0xcf:
		if br.Len() >= 8 {
			_, _ = br.Read(s.scratch[1:9])
			return binary.BigEndian.Uint64(s.scratch[1:9]), nil
		}
	case 0xd0:
		if br.Len() >= 1 {
			var b byte
			b, _ = br.ReadByte()
			var signed = int8(b)
			if signed < 0 {
				return 0, r.fail(ErrOverflow)
			}

			return uint64(signed), nil
		}
	case 0xd1:
		if br.Len() >= 2 {
			_, _ = br.Read(s.scratch[1:3])
			var signed = int16(binary.BigEndian.Uint16(s.scratch[1:3]))
			if signed < 0 {
				return 0, r.fail(ErrOverflow)
			}

			return uint64(signed), nil
		}
	case 0xd2:
		if br.Len() >= 4 {
			_, _ = br.Read(s.scratch[1:5])
			var signed = int32(binary.BigEndian.Uint32(s.scratch[1:5]))
			if signed < 0 {
				return 0, r.fail(ErrOverflow)
			}

			return uint64(signed), nil
		}
	case 0xd3:
		if br.Len() >= 8 {
			_, _ = br.Read(s.scratch[1:9])
			var signed = int64(binary.BigEndian.Uint64(s.scratch[1:9]))
			if signed < 0 {
				return 0, r.fail(ErrOverflow)
			}

			return uint64(signed), nil
		}
	default:
		return 0, r.fail(readTypeError(tag))
	}

	return r.decodeTaggedUint64(tag)
}

func (r *Reader) decodeTaggedUint64(tag byte) (value uint64, err error) {
	switch tag {
	case 0xcc:
		if err = r.readScalarBody("decode uint64", 2); err != nil {
			return 0, err
		}

		return uint64(r.state.scratch[1]), nil
	case 0xcd:
		if err = r.readScalarBody("decode uint64", 3); err != nil {
			return 0, err
		}

		return uint64(binary.BigEndian.Uint16(r.state.scratch[1:3])), nil
	case 0xce:
		if err = r.readScalarBody("decode uint64", 5); err != nil {
			return 0, err
		}

		return uint64(binary.BigEndian.Uint32(r.state.scratch[1:5])), nil
	case 0xcf:
		if err = r.readScalarBody("decode uint64", 9); err != nil {
			return 0, err
		}

		return binary.BigEndian.Uint64(r.state.scratch[1:9]), nil
	case 0xd0:
		if err = r.readScalarBody("decode uint64", 2); err != nil {
			return 0, err
		}

		var signed = int8(r.state.scratch[1])
		if signed < 0 {
			return 0, r.fail(ErrOverflow)
		}

		return uint64(signed), nil
	case 0xd1:
		if err = r.readScalarBody("decode uint64", 3); err != nil {
			return 0, err
		}

		var signed = int16(binary.BigEndian.Uint16(r.state.scratch[1:3]))
		if signed < 0 {
			return 0, r.fail(ErrOverflow)
		}

		return uint64(signed), nil
	case 0xd2:
		if err = r.readScalarBody("decode uint64", 5); err != nil {
			return 0, err
		}

		var signed = int32(binary.BigEndian.Uint32(r.state.scratch[1:5]))
		if signed < 0 {
			return 0, r.fail(ErrOverflow)
		}

		return uint64(signed), nil
	case 0xd3:
		if err = r.readScalarBody("decode uint64", 9); err != nil {
			return 0, err
		}

		var signed = int64(binary.BigEndian.Uint64(r.state.scratch[1:9]))
		if signed < 0 {
			return 0, r.fail(ErrOverflow)
		}

		return uint64(signed), nil
	default:
		return 0, r.fail(readTypeError(tag))
	}
}

// DecodeFloat32 accepts float32 encodings and preserves their bits.
// It does not narrow float64; failures return positive zero.
func (r *Reader) DecodeFloat32() (value float32, err error) {
	var tag byte
	if tag, err = r.readTag("decode float32"); err != nil {
		return 0, err
	}

	if tag != 0xca {
		return 0, r.fail(readTypeError(tag))
	}

	if err = r.readScalarBody("decode float32", 5); err != nil {
		return 0, err
	}

	return math.Float32frombits(binary.BigEndian.Uint32(r.state.scratch[1:5])), nil
}

// DecodeFloat64 preserves float64 bits or widens float32 with Go's conversion.
// Widened NaN payload bits are unspecified; failures return positive zero.
func (r *Reader) DecodeFloat64() (value float64, err error) {
	var s = r.state
	if s != nil && s.err == nil && !s.eof && !s.hasTag && s.reader != nil {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok {
				var tag byte
				if tag, err = br.ReadByte(); err != nil {
					s.eof = true
					return 0, r.fail(r.sourceError("decode float64", io.EOF))
				}

				if tag == 0xcb && br.Len() >= 8 {
					_, _ = br.Read(s.scratch[1:9])
					return math.Float64frombits(binary.BigEndian.Uint64(s.scratch[1:9])), nil
				}

				if tag == 0xca && br.Len() >= 4 {
					_, _ = br.Read(s.scratch[1:5])
					return float64(math.Float32frombits(binary.BigEndian.Uint32(s.scratch[1:5]))), nil
				}

				return r.decodeTaggedFloat64(tag)
			}
		} else if s.kind == readerKindBytesBuffer {
			if bb, ok := s.reader.(*bytes.Buffer); ok {
				var raw = bb.Bytes()
				if len(raw) >= 9 && raw[0] == 0xcb {
					_ = bb.Next(9)
					return math.Float64frombits(binary.BigEndian.Uint64(raw[1:9])), nil
				}

				if len(raw) >= 5 && raw[0] == 0xca {
					_ = bb.Next(5)
					return float64(math.Float32frombits(binary.BigEndian.Uint32(raw[1:5]))), nil
				}
			}
		} else {
			var n int
			n, err = s.reader.Read(s.scratch[:1])
			if n == 1 && err == nil {
				var tag = s.scratch[0]
				if tag == 0xcb {
					n, err = s.reader.Read(s.scratch[1:9])
					if n == 8 && err == nil {
						return math.Float64frombits(binary.BigEndian.Uint64(s.scratch[1:9])), nil
					}

					if _, err = r.readFullContinue("decode float64", s.scratch[1:9], true, n, err); err != nil {
						return 0, r.fail(err)
					}

					return math.Float64frombits(binary.BigEndian.Uint64(s.scratch[1:9])), nil
				}

				return r.decodeTaggedFloat64(tag)
			}

			if _, err = r.readFullContinue("decode float64", s.scratch[:1], false, n, err); err != nil {
				return 0, r.fail(err)
			}

			return r.decodeTaggedFloat64(s.scratch[0])
		}
	}

	return r.decodeFloat64Slow()
}

func (r *Reader) decodeFloat64Slow() (value float64, err error) {
	var tag byte
	if tag, err = r.readTag("decode float64"); err != nil {
		return 0, err
	}

	return r.decodeTaggedFloat64(tag)
}

func (r *Reader) decodeTaggedFloat64(tag byte) (value float64, err error) {
	switch tag {
	case 0xcb:
		if err = r.readScalarBody("decode float64", 9); err != nil {
			return 0, err
		}

		return math.Float64frombits(binary.BigEndian.Uint64(r.state.scratch[1:9])), nil
	case 0xca:
		if err = r.readScalarBody("decode float64", 5); err != nil {
			return 0, err
		}

		return float64(math.Float32frombits(binary.BigEndian.Uint32(r.state.scratch[1:5]))), nil
	default:
		return 0, r.fail(readTypeError(tag))
	}
}

// DecodeArrayHeader consumes only a header and returns its element count.
// Success does not require or validate children; callers traverse them explicitly.
func (r *Reader) DecodeArrayHeader() (count uint32, err error) {
	return r.readContainerHeader("decode array header", false)
}

// DecodeMapHeader consumes only a header and returns its key/value pair count.
// It does not validate children or apply Skip limits. Failures return zero.
func (r *Reader) DecodeMapHeader() (count uint32, err error) {
	return r.readContainerHeader("decode map header", true)
}

func (r *Reader) readContainerHeader(operation string, isMap bool) (count uint32, err error) {
	var (
		s   = r.state
		tag byte
	)

	if s != nil && s.err == nil && !s.eof && !s.hasTag && s.reader != nil {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok {
				if tag, err = br.ReadByte(); err != nil {
					s.eof = true
					return 0, r.fail(r.sourceError(operation, io.EOF))
				}

				if !isMap && tag >= 0x90 && tag <= 0x9f || isMap && tag >= 0x80 && tag <= 0x8f {
					return uint32(tag & 0x0f), nil
				}

				return r.readContainerHeaderTagged(operation, isMap, tag)
			}
		} else if s.kind == readerKindBytesBuffer {
			if bb, ok := s.reader.(*bytes.Buffer); ok {
				if tag, err = bb.ReadByte(); err != nil {
					s.eof = true
					return 0, r.fail(r.sourceError(operation, io.EOF))
				}

				if !isMap && tag >= 0x90 && tag <= 0x9f || isMap && tag >= 0x80 && tag <= 0x8f {
					return uint32(tag & 0x0f), nil
				}

				return r.readContainerHeaderTagged(operation, isMap, tag)
			}
		} else {
			var n int
			n, err = s.reader.Read(s.scratch[:1])
			if n == 1 && err == nil {
				tag = s.scratch[0]
				if !isMap && tag >= 0x90 && tag <= 0x9f || isMap && tag >= 0x80 && tag <= 0x8f {
					return uint32(tag & 0x0f), nil
				}

				return r.readContainerHeaderTagged(operation, isMap, tag)
			}

			if _, err = r.readFullContinue(operation, s.scratch[:1], false, n, err); err != nil {
				return 0, r.fail(err)
			}

			tag = s.scratch[0]
			if !isMap && tag >= 0x90 && tag <= 0x9f || isMap && tag >= 0x80 && tag <= 0x8f {
				return uint32(tag & 0x0f), nil
			}

			return r.readContainerHeaderTagged(operation, isMap, tag)
		}
	}

	if tag, err = r.readTag(operation); err != nil {
		return 0, err
	}

	if !isMap && tag >= 0x90 && tag <= 0x9f || isMap && tag >= 0x80 && tag <= 0x8f {
		return uint32(tag & 0x0f), nil
	}

	return r.readContainerHeaderTagged(operation, isMap, tag)
}

func (r *Reader) readContainerHeaderTagged(operation string, isMap bool, tag byte) (count uint32, err error) {
	switch {
	case !isMap && tag == 0xdc || isMap && tag == 0xde:
		if err = r.readScalarBody(operation, 3); err != nil {
			return 0, err
		}

		return uint32(binary.BigEndian.Uint16(r.state.scratch[1:3])), nil
	case !isMap && tag == 0xdd || isMap && tag == 0xdf:
		if err = r.readScalarBody(operation, 5); err != nil {
			return 0, err
		}

		return binary.BigEndian.Uint32(r.state.scratch[1:5]), nil
	default:
		return 0, r.fail(readTypeError(tag))
	}
}

// DecodeString returns owned, byte-preserving contents within MaxPayloadBytes.
// Failures return an empty string and may consume input; no UTF-8 validation occurs.
func (r *Reader) DecodeString() (value string, err error) {
	var payload []byte
	if payload, err = r.readStringPayload(); err != nil {
		return "", err
	}

	return string(payload), nil
}

func (r *Reader) readStringPayload() (value []byte, err error) {
	var s = r.state
	if s != nil && s.err == nil && !s.eof && !s.hasTag && s.reader != nil {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok {
				var tag byte
				if tag, err = br.ReadByte(); err != nil {
					s.eof = true
					return nil, r.fail(r.sourceError("decode string", io.EOF))
				}

				if tag >= 0xa0 && tag <= 0xbf {
					var length = int(tag & 0x1f)
					if uint64(length) > s.limits.MaxPayloadBytes {
						return nil, r.fail(ErrLimitExceeded)
					}

					if length == 0 {
						return nil, nil
					}

					if br.Len() < length {
						_, _ = br.Seek(0, io.SeekEnd)
						s.eof = true
						return nil, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
					}

					if length <= len(s.scratch) {
						value = s.scratch[:length]
					} else {
						value = r.payloadBuffer(length)
					}

					_, _ = br.Read(value)
					return value, nil
				}

				return r.readStringPayloadTagged(tag)
			}
		} else if s.kind == readerKindBytesBuffer {
			if bb, ok := s.reader.(*bytes.Buffer); ok {
				var tag byte
				if tag, err = bb.ReadByte(); err != nil {
					s.eof = true
					return nil, r.fail(r.sourceError("decode string", io.EOF))
				}

				if tag >= 0xa0 && tag <= 0xbf {
					var length = int(tag & 0x1f)
					if uint64(length) > s.limits.MaxPayloadBytes {
						return nil, r.fail(ErrLimitExceeded)
					}

					if length == 0 {
						return nil, nil
					}

					if bb.Len() < length {
						_ = bb.Next(bb.Len())
						s.eof = true
						return nil, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
					}

					return bb.Next(length), nil
				}

				return r.readStringPayloadTagged(tag)
			}
		} else {
			var n int
			n, err = s.reader.Read(s.scratch[:1])
			if n == 1 && err == nil {
				var tag = s.scratch[0]
				if tag >= 0xa0 && tag <= 0xbf {
					var length = int(tag & 0x1f)
					if uint64(length) > s.limits.MaxPayloadBytes {
						return nil, r.fail(ErrLimitExceeded)
					}

					if length == 0 {
						return nil, nil
					}

					if length <= len(s.scratch) {
						value = s.scratch[:length]
					} else {
						value = r.payloadBuffer(length)
					}

					n, err = s.reader.Read(value)
					if n == length && err == nil {
						return value, nil
					}

					if _, err = r.readFullContinue("decode string", value, true, n, err); err != nil {
						return nil, r.fail(err)
					}

					return value, nil
				}

				return r.readStringPayloadTagged(tag)
			}

			if _, err = r.readFullContinue("decode string", s.scratch[:1], false, n, err); err != nil {
				return nil, r.fail(err)
			}

			return r.readStringPayloadTagged(s.scratch[0])
		}
	}

	return r.readStringPayloadSlow()
}

func (r *Reader) readStringPayloadSlow() (value []byte, err error) {
	var tag byte
	if tag, err = r.readTag("decode string"); err != nil {
		return nil, err
	}

	return r.readStringPayloadTagged(tag)
}

func (r *Reader) readStringPayloadTagged(tag byte) (value []byte, err error) {
	var length uint64
	if tag >= 0xa0 && tag <= 0xbf {
		length = uint64(tag & 0x1f)
	} else {
		switch tag {
		case 0xd9:
			if err = r.readScalarBody("decode string", 2); err != nil {
				return nil, err
			}

			length = uint64(r.state.scratch[1])
		case 0xda:
			if err = r.readScalarBody("decode string", 3); err != nil {
				return nil, err
			}

			length = uint64(binary.BigEndian.Uint16(r.state.scratch[1:3]))
		case 0xdb:
			if err = r.readScalarBody("decode string", 5); err != nil {
				return nil, err
			}

			length = uint64(binary.BigEndian.Uint32(r.state.scratch[1:5]))
		default:
			return nil, r.fail(readTypeError(tag))
		}
	}

	if length > r.state.limits.MaxPayloadBytes {
		return nil, r.fail(ErrLimitExceeded)
	}

	if length > uint64(^uint(0)>>1) {
		return nil, r.fail(ErrOverflow)
	}

	if length == 0 {
		return nil, nil
	}

	var s = r.state
	if s.eof {
		return nil, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
	}

	if !s.hasTag && s.kind != readerKindGeneric {
		if s.kind == readerKindBytesBuffer {
			if bb, ok := s.reader.(*bytes.Buffer); ok {
				if uint64(bb.Len()) < length {
					_ = bb.Next(bb.Len())
					s.eof = true
					return nil, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
				}

				return bb.Next(int(length)), nil
			}
		} else if br, ok := s.reader.(*bytes.Reader); ok {
			if uint64(br.Len()) < length {
				_, _ = br.Seek(0, io.SeekEnd)
				s.eof = true
				return nil, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
			}

			if length <= uint64(len(r.state.scratch)) {
				value = r.state.scratch[:int(length)]
			} else if length <= payloadBufferSize {
				value = r.payloadBuffer(int(length))
			} else {
				value = make([]byte, int(length))
			}

			_, _ = br.Read(value)
			return value, nil
		}
	}

	if length <= uint64(len(r.state.scratch)) {
		value = r.state.scratch[:int(length)]
		if _, err = r.readFull("decode string", value, true); err != nil {
			return nil, r.fail(err)
		}

		return value, nil
	}

	if length <= payloadBufferSize {
		value = r.payloadBuffer(int(length))
		if _, err = r.readFull("decode string", value, true); err != nil {
			return nil, r.fail(err)
		}

		return value, nil
	}

	return r.readStreamingPayload("decode string", int(length))
}

// DecodeBytes returns owned binary contents within MaxPayloadBytes.
// Empty binary succeeds with a non-nil slice; failures return nil.
func (r *Reader) DecodeBytes() (value []byte, err error) {
	return r.readPayload("decode bytes", false, nil)
}

// DecodeStringTo copies a string's original bytes to dst using bounded memory.
// The returned n counts accepted payload bytes, including partial failed writes.
// A nil destination fails before I/O; transfer failures remain terminal until Reset.
func (r *Reader) DecodeStringTo(dst io.Writer) (n uint64, err error) {
	return r.decodeTo("decode string to", dst, true)
}

// DecodeBytesTo copies binary to dst independently of MaxPayloadBytes.
// The returned n excludes the header; a failed transfer does not drain its input.
// A nil destination is invalid even when the wire payload is empty.
func (r *Reader) DecodeBytesTo(dst io.Writer) (n uint64, err error) {
	return r.decodeTo("decode bytes to", dst, false)
}

// Skip consumes one complete supported value without materializing its contents.
// It applies per-call depth, value, and wire-byte limits and leaves the next value.
// A failure is terminal until Reset; extensions remain unsupported.
func (r *Reader) Skip() (err error) {
	if err = r.ready(); err != nil {
		return err
	}

	var (
		state = skipState{
			remainingBytes:  r.state.limits.MaxSkipBytes,
			remainingValues: r.state.limits.MaxSkipValues,
			outstanding:     1,
		}
		children  uint64
		container bool
	)

	for state.outstanding > 0 {
		for state.depth > 0 && state.children[state.depth-1] == 0 {
			state.depth--
		}
		state.outstanding--
		state.remainingValues--
		if state.depth > 0 {
			state.children[state.depth-1]--
		}

		if children, container, err = r.skipValue(&state); err != nil {
			return r.fail(err)
		}

		if err = r.skipChildren(&state, children, container); err != nil {
			return r.fail(err)
		}
	}
	return nil
}

func (r *Reader) skipValue(state *skipState) (children uint64, container bool, err error) {
	if err = r.readSkip(state, r.state.scratch[:1]); err != nil {
		return 0, false, err
	}

	var tag = r.state.scratch[0]
	switch {
	case tag <= 0x7f || tag >= 0xe0 || tag == 0xc0 || tag == 0xc2 || tag == 0xc3:
		return 0, false, nil
	case tag >= 0x80 && tag <= 0x8f:
		return uint64(tag&0x0f) * 2, true, nil
	case tag >= 0x90 && tag <= 0x9f:
		return uint64(tag & 0x0f), true, nil
	case tag >= 0xa0 && tag <= 0xbf:
		return 0, false, r.skipPayload(state, uint64(tag&0x1f))
	default:
		return r.skipTaggedValue(state, tag)
	}
}

func (r *Reader) skipTaggedValue(state *skipState, tag byte) (children uint64, container bool, err error) {
	switch tag {
	case 0xcc, 0xd0:
		return 0, false, r.readSkip(state, r.state.scratch[1:2])
	case 0xcd, 0xd1:
		return 0, false, r.readSkip(state, r.state.scratch[1:3])
	case 0xce, 0xd2, 0xca:
		return 0, false, r.readSkip(state, r.state.scratch[1:5])
	case 0xcf, 0xd3, 0xcb:
		return 0, false, r.readSkip(state, r.state.scratch[1:9])
	case 0xc4, 0xd9:
		return 0, false, r.skipPayloadValue(state, 1)
	case 0xc5, 0xda:
		return 0, false, r.skipPayloadValue(state, 2)
	case 0xc6, 0xdb:
		return 0, false, r.skipPayloadValue(state, 4)
	case 0xdc, 0xde:
		return r.skipContainerValue(state, 2, tag == 0xde)
	case 0xdd, 0xdf:
		return r.skipContainerValue(state, 4, tag == 0xdf)
	default:
		return 0, false, readTypeError(tag)
	}
}

func (r *Reader) skipPayloadValue(state *skipState, width int) (err error) {
	var length uint64
	if length, err = r.readSkipLength(state, width); err != nil {
		return err
	}

	return r.skipPayload(state, length)
}

func (r *Reader) skipContainerValue(state *skipState, width int, isMap bool) (children uint64, container bool, err error) {
	if children, err = r.readSkipLength(state, width); err != nil {
		return 0, false, err
	}

	if isMap {
		children *= 2
	}

	return children, true, nil
}

func (r *Reader) readSkipLength(state *skipState, width int) (length uint64, err error) {
	switch width {
	case 1:
		if err = r.readSkip(state, r.state.scratch[1:2]); err != nil {
			return 0, err
		}

		return uint64(r.state.scratch[1]), nil
	case 2:
		if err = r.readSkip(state, r.state.scratch[1:3]); err != nil {
			return 0, err
		}

		return uint64(binary.BigEndian.Uint16(r.state.scratch[1:3])), nil
	default:
		if err = r.readSkip(state, r.state.scratch[1:5]); err != nil {
			return 0, err
		}

		return uint64(binary.BigEndian.Uint32(r.state.scratch[1:5])), nil
	}
}

func (r *Reader) skipChildren(state *skipState, children uint64, container bool) (err error) {
	if container && state.depth == r.state.limits.MaxSkipDepth {
		return ErrLimitExceeded
	}

	if state.outstanding > state.remainingValues || children > state.remainingValues-state.outstanding {
		return ErrLimitExceeded
	}

	if state.outstanding > state.remainingBytes || children > state.remainingBytes-state.outstanding {
		return ErrLimitExceeded
	}

	state.outstanding += children
	if children > 0 && state.depth < uint32(len(state.children)) {
		state.children[state.depth] = children
		state.depth++
	}

	return nil
}

func (r *Reader) skipPayload(state *skipState, length uint64) (err error) {
	if length > state.remainingBytes {
		return ErrLimitExceeded
	}

	if length == 0 {
		return nil
	}

	var s = r.state
	if !s.hasTag && !s.eof && s.kind != readerKindGeneric {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok && uint64(br.Len()) >= length {
				_, _ = br.Seek(int64(length), io.SeekCurrent)
				state.remainingBytes -= length
				state.started = true
				return nil
			}
		} else if bb, ok := s.reader.(*bytes.Buffer); ok && uint64(bb.Len()) >= length {
			_ = bb.Next(int(length))
			state.remainingBytes -= length
			state.started = true
			return nil
		}
	}

	if length <= shortSkipScratchSize {
		return r.readSkip(state, r.state.scratch[:int(length)])
	}

	for length > 0 {
		var chunk = r.payloadBuffer(payloadBufferSize)
		if length < uint64(len(chunk)) {
			chunk = chunk[:int(length)]
		}

		if err = r.readSkip(state, chunk); err != nil {
			return err
		}

		length -= uint64(len(chunk))
	}
	return nil
}

func (r *Reader) readSkip(state *skipState, dst []byte) (err error) {
	if uint64(len(dst)) > state.remainingBytes {
		return ErrLimitExceeded
	}

	var n int
	n, err = r.readFull("skip", dst, state.started)
	state.remainingBytes -= uint64(n)
	if n > 0 {
		state.started = true
	}

	return err
}

func (r *Reader) readPayloadHeader(operation string, isString bool) (length uint64, err error) {
	var tag byte
	if tag, err = r.readTag(operation); err != nil {
		return 0, err
	}

	if isString && tag >= 0xa0 && tag <= 0xbf {
		return uint64(tag & 0x1f), nil
	}

	switch {
	case isString && tag == 0xd9 || !isString && tag == 0xc4:
		if err = r.readScalarBody(operation, 2); err != nil {
			return 0, err
		}

		return uint64(r.state.scratch[1]), nil
	case isString && tag == 0xda || !isString && tag == 0xc5:
		if err = r.readScalarBody(operation, 3); err != nil {
			return 0, err
		}

		return uint64(binary.BigEndian.Uint16(r.state.scratch[1:3])), nil
	case isString && tag == 0xdb || !isString && tag == 0xc6:
		if err = r.readScalarBody(operation, 5); err != nil {
			return 0, err
		}

		return uint64(binary.BigEndian.Uint32(r.state.scratch[1:5])), nil
	default:
		return 0, r.fail(readTypeError(tag))
	}
}

// readPayload checks limits before reusing dst, which partial failed reads may overwrite.
func (r *Reader) readPayload(operation string, isString bool, dst []byte) (value []byte, err error) {
	var length uint64
	if length, err = r.readPayloadHeader(operation, isString); err != nil {
		return nil, err
	}

	if length > r.state.limits.MaxPayloadBytes {
		return nil, r.fail(ErrLimitExceeded)
	}

	if length > uint64(^uint(0)>>1) {
		return nil, r.fail(ErrOverflow)
	}

	if length == 0 {
		if isString {
			return r.state.scratch[:0], nil
		}

		if dst != nil {
			return dst[:0], nil
		}

		return make([]byte, 0), nil
	}

	var s = r.state
	if s.eof {
		return nil, r.fail(r.sourceError(operation, io.ErrUnexpectedEOF))
	}

	if !s.hasTag && s.kind != readerKindGeneric {
		var handled bool
		if value, handled, err = r.readMemoryPayload(operation, isString, int(length), dst); handled {
			return value, err
		}
	}

	if length > payloadBufferSize && (dst == nil || length > uint64(cap(dst))) {
		return r.readStreamingPayload(operation, int(length))
	}

	value = r.payloadTarget(isString, int(length), dst)
	if err = r.fillPayload(operation, value); err != nil {
		return nil, err
	}

	return value, nil
}

func (r *Reader) readMemoryPayload(operation string, isString bool, length int, dst []byte) (value []byte, handled bool, err error) {
	var s = r.state
	if s.kind == readerKindBytesReader {
		if br, ok := s.reader.(*bytes.Reader); ok {
			if br.Len() < length {
				_, _ = br.Seek(0, io.SeekEnd)
				s.eof = true
				return nil, true, r.fail(r.sourceError(operation, io.ErrUnexpectedEOF))
			}

			value = r.payloadTarget(isString, length, dst)
			_, _ = br.Read(value)
			return value, true, nil
		}
	} else if bb, ok := s.reader.(*bytes.Buffer); ok {
		if bb.Len() < length {
			_ = bb.Next(bb.Len())
			s.eof = true
			return nil, true, r.fail(r.sourceError(operation, io.ErrUnexpectedEOF))
		}

		value = r.payloadTarget(isString, length, dst)
		_, _ = bb.Read(value)
		return value, true, nil
	}

	return nil, false, nil
}

func (r *Reader) fillPayload(operation string, value []byte) (err error) {
	for remaining := value; len(remaining) > 0; {
		var chunk = remaining
		if len(chunk) > payloadBufferSize {
			chunk = chunk[:payloadBufferSize]
		}

		if _, err = r.readFull(operation, chunk, true); err != nil {
			return r.fail(err)
		}

		remaining = remaining[len(chunk):]
	}
	return nil
}

func (r *Reader) payloadTarget(isString bool, length int, dst []byte) (value []byte) {
	if isString && length <= len(r.state.scratch) {
		return r.state.scratch[:length]
	}

	if isString && length <= payloadBufferSize {
		return r.payloadBuffer(length)
	}

	if dst != nil && length <= cap(dst) {
		return dst[:length]
	}

	return make([]byte, length)
}

func (r *Reader) readStreamingPayload(operation string, length int) (value []byte, err error) {
	value = make([]byte, 0, min(length, payloadBufferSize))
	for len(value) < length {
		var chunkSize = min(length-len(value), payloadBufferSize)
		if len(value)+chunkSize > cap(value) {
			var nextCap int
			if cap(value) > length/2 {
				nextCap = length
			} else {
				nextCap = cap(value) * 2
			}

			var grown = make([]byte, len(value), nextCap)
			copy(grown, value)
			value = grown
		}

		var chunk = value[len(value) : len(value)+chunkSize]
		if _, err = r.readFull(operation, chunk, true); err != nil {
			return nil, r.fail(err)
		}

		value = value[:len(value)+chunkSize]
	}
	return value, nil
}

func (r *Reader) decodeTo(operation string, dst io.Writer, isString bool) (n uint64, err error) {
	if err = r.ready(); err != nil {
		return 0, err
	}

	if dst == nil {
		return 0, ErrInvalidArgument
	}

	var length uint64
	if length, err = r.readPayloadHeader(operation, isString); err != nil {
		return 0, err
	}

	return r.copyPayloadTo(operation, dst, length)
}

func (r *Reader) copyPayloadTo(operation string, dst io.Writer, remaining uint64) (n uint64, err error) {
	var (
		chunk   []byte
		read    int
		written int
		readErr error
	)

	for remaining > 0 {
		chunk = r.payloadBuffer(payloadBufferSize)
		if remaining < uint64(len(chunk)) {
			chunk = chunk[:int(remaining)]
		}

		read, readErr = r.readFull(operation, chunk, true)
		if read > 0 {
			written, err = dst.Write(chunk[:read])
			n += uint64(written)
			if err == nil && written != read {
				err = io.ErrShortWrite
			}

			if err != nil {
				return n, r.fail(fmt.Errorf("messagepack: %s destination: %w", operation, err))
			}

			remaining -= uint64(read)
		}

		if readErr != nil {
			return n, r.fail(readErr)
		}
	}
	return n, nil
}

func (r *Reader) payloadBuffer(size int) (buffer []byte) {
	if size <= 0 {
		return nil
	}

	var buf = r.state.buffer
	if len(buf) < size {
		buf = make([]byte, size)
		r.state.buffer = buf
	}

	return buf[:size]
}

func (r *Reader) ready() (err error) {
	if r.state == nil {
		return ErrUninitialized
	}

	if r.state.err != nil {
		return r.state.err
	}

	if r.state.reader == nil {
		return ErrUninitialized
	}

	return nil
}

func (r *Reader) fail(err error) (out error) {
	if err != nil {
		r.state.err = err
	}

	return err
}

func (r *Reader) sourceError(operation string, err error) (out error) {
	return fmt.Errorf("messagepack: %s source: %w", operation, err)
}

func (r *Reader) readTag(operation string) (tag byte, err error) {
	if err = r.ready(); err != nil {
		return 0, err
	}

	var s = r.state
	if s.hasTag {
		s.hasTag = false
		return s.tag, nil
	}

	if !s.eof {
		if s.kind != readerKindGeneric {
			if s.kind == readerKindBytesReader {
				if br, ok := s.reader.(*bytes.Reader); ok {
					if tag, err = br.ReadByte(); err == nil {
						return tag, nil
					}

					s.eof = true
					return 0, r.fail(r.sourceError(operation, io.EOF))
				}
			} else if bb, ok := s.reader.(*bytes.Buffer); ok {
				if tag, err = bb.ReadByte(); err == nil {
					return tag, nil
				}

				s.eof = true
				return 0, r.fail(r.sourceError(operation, io.EOF))
			}
		}

		var n int
		n, err = s.reader.Read(r.state.scratch[:1])
		if n == 1 && err == nil {
			return r.state.scratch[0], nil
		}

		if _, err = r.readFullContinue(operation, r.state.scratch[:1], false, n, err); err != nil {
			return 0, r.fail(err)
		}

		return r.state.scratch[0], nil
	}

	return 0, r.fail(r.sourceError(operation, io.EOF))
}

// peekTag retains only the current value's tag for the next typed operation or hook.
func (r *Reader) peekTag() (tag byte, err error) {
	if err = r.ready(); err != nil {
		return 0, err
	}

	if r.state.hasTag {
		return r.state.tag, nil
	}

	if tag, err = r.readTag("decode reflected value"); err != nil {
		return 0, err
	}

	r.state.tag = tag
	r.state.hasTag = true
	return tag, nil
}

func (r *Reader) readScalarBody(operation string, size int) (err error) {
	var (
		s   = r.state
		dst = s.scratch[1:size]
	)

	if !s.eof {
		if s.kind != readerKindGeneric {
			if s.kind == readerKindBytesReader {
				if br, ok := s.reader.(*bytes.Reader); ok && br.Len() >= len(dst) {
					_, _ = br.Read(dst)
					return nil
				}
			} else if bb, ok := s.reader.(*bytes.Buffer); ok && bb.Len() >= len(dst) {
				_, _ = bb.Read(dst)
				return nil
			}
		} else {
			var n int
			n, err = s.reader.Read(dst)
			if n == len(dst) && err == nil {
				return nil
			}

			if _, err = r.readFullContinue(operation, dst, true, n, err); err != nil {
				return r.fail(err)
			}

			return nil
		}
	}

	if _, err = r.readFull(operation, dst, true); err != nil {
		return r.fail(err)
	}

	return nil
}

// readFull preserves partial counts for later bounded transfers; callers latch errors.
func (r *Reader) readFull(operation string, dst []byte, started bool) (n int, err error) {
	if len(dst) == 0 {
		return 0, nil
	}

	var s = r.state
	if !s.hasTag && !s.eof {
		if s.kind != readerKindGeneric {
			if s.kind == readerKindBytesReader {
				if br, ok := s.reader.(*bytes.Reader); ok && br.Len() >= len(dst) {
					n, _ = br.Read(dst)
					return n, nil
				}
			} else if bb, ok := s.reader.(*bytes.Buffer); ok && bb.Len() >= len(dst) {
				n, _ = bb.Read(dst)
				return n, nil
			}
		}

		n, err = s.reader.Read(dst)
		if n == len(dst) && err == nil {
			return n, nil
		}

		return r.readFullContinue(operation, dst, started, n, err)
	}

	if s.hasTag {
		dst[0] = s.tag
		s.hasTag = false
		return r.readFullLoop(operation, dst, started, 1, 0)
	}

	return r.readFullLoop(operation, dst, started, 0, 0)
}

func (r *Reader) readFullContinue(operation string, dst []byte, started bool, read int, err error) (n int, outErr error) {
	var empty int
	n = read
	if err != nil {
		if errors.Is(err, io.EOF) {
			r.state.eof = true
			if n == len(dst) {
				return n, nil
			}

			if started || n > 0 {
				err = io.ErrUnexpectedEOF
			}

			return n, r.sourceError(operation, err)
		}

		return n, r.sourceError(operation, err)
	}

	if read == 0 {
		empty = 1
	}

	return r.readFullLoop(operation, dst, started, n, empty)
}

func (r *Reader) readFullLoop(operation string, dst []byte, started bool, n int, empty int) (outN int, err error) {
	var read int
	for n < len(dst) {
		if r.state.eof {
			err = io.EOF
			read = 0
		} else {
			read, err = r.state.reader.Read(dst[n:])
		}

		n += read
		if err != nil && errors.Is(err, io.EOF) {
			r.state.eof = true
			if n == len(dst) {
				return n, nil
			}

			if started || n > 0 {
				err = io.ErrUnexpectedEOF
			}

			return n, r.sourceError(operation, err)
		}

		if err != nil {
			return n, r.sourceError(operation, err)
		}

		if read > 0 {
			empty = 0
			continue
		}

		empty++
		if empty == maximumConsecutiveEmptyReads {
			return n, r.sourceError(operation, io.ErrNoProgress)
		}
	}
	return n, nil
}

func (r *Reader) knownRemainingBytes() (remaining uint64, known bool) {
	var s = r.state
	if s == nil || s.eof || s.hasTag || s.kind == readerKindGeneric {
		return 0, false
	}

	return s.remainingBytes()
}

func (r *Reader) decodeInt64Slice(dst []int64) (handled bool, err error) {
	var s = r.state
	if s == nil || s.err != nil || s.eof || s.hasTag || s.kind == readerKindGeneric {
		return false, nil
	}

	if s.kind == readerKindBytesBuffer {
		var (
			bb *bytes.Buffer
			ok bool
		)

		if bb, ok = s.reader.(*bytes.Buffer); !ok {
			return false, nil
		}

		return true, r.decodeInt64SliceBuffer(bb, dst)
	}

	var (
		br *bytes.Reader
		ok bool
	)

	if br, ok = s.reader.(*bytes.Reader); !ok {
		return false, nil
	}

	return true, r.decodeInt64SliceReader(br, dst)
}

func (r *Reader) decodeInt64SliceBuffer(bb *bytes.Buffer, dst []int64) (err error) {
	var (
		raw     = bb.Bytes()
		rem     = raw
		decoded int
	)

	if decoded, rem, err = decodeInt64SliceFast(rem, dst); err != nil {
		_ = bb.Next(len(raw) - len(rem))
		return r.fail(err)
	}

	for index := decoded; index < len(dst); index++ {
		if len(rem) == 0 {
			_ = bb.Next(len(raw))
			r.state.eof = true
			return r.fail(r.sourceError("decode int64", io.EOF))
		}

		var tag = rem[0]
		rem = rem[1:]
		if tag <= 0x7f {
			dst[index] = int64(tag)
			continue
		}

		if tag >= 0xe0 {
			dst[index] = int64(int8(tag))
			continue
		}

		var (
			value int64
			step  int
		)

		if value, step, err = decodeTaggedInt64Bytes(tag, rem); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				_ = bb.Next(len(raw))
				r.state.eof = true
				return r.fail(r.sourceError("decode int64", io.ErrUnexpectedEOF))
			}

			_ = bb.Next(len(raw) - len(rem) + step)
			return r.fail(err)
		}

		rem = rem[step:]
		dst[index] = value
	}
	_ = bb.Next(len(raw) - len(rem))
	return nil
}

func (r *Reader) decodeInt64SliceReader(br *bytes.Reader, dst []int64) (err error) {
	var (
		buf     [256]byte
		n       int
		rem     []byte
		hasMore bool
		index   int
	)

	n, _ = br.Read(buf[:])
	rem = buf[:n]
	hasMore = br.Len() > 0
	for index < len(dst) {
		if len(rem) >= 9 {
			var decoded int
			if decoded, rem, err = decodeInt64SliceFast(rem, dst[index:]); err != nil {
				if len(rem) > 0 {
					_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
				}

				return r.fail(err)
			}

			index += decoded
			if index == len(dst) {
				break
			}
		}

		if hasMore {
			var kept = copy(buf[:], rem)
			n, _ = br.Read(buf[kept:])
			rem = buf[:kept+n]
			hasMore = br.Len() > 0
			if len(rem) >= 9 {
				continue
			}
		}

		if len(rem) == 0 {
			r.state.eof = true
			return r.fail(r.sourceError("decode int64", io.EOF))
		}

		var tag = rem[0]
		rem = rem[1:]
		if tag <= 0x7f {
			dst[index] = int64(tag)
			index++
			continue
		}

		if tag >= 0xe0 {
			dst[index] = int64(int8(tag))
			index++
			continue
		}

		var (
			value int64
			step  int
		)

		if value, step, err = decodeTaggedInt64Bytes(tag, rem); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				r.state.eof = true
				return r.fail(r.sourceError("decode int64", io.ErrUnexpectedEOF))
			}

			rem = rem[step:]
			if len(rem) > 0 {
				_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
			}

			return r.fail(err)
		}

		rem = rem[step:]
		dst[index] = value
		index++
	}
	if len(rem) > 0 {
		_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
	}

	return nil
}

func decodeInt64SliceFast(rem []byte, dst []int64) (decoded int, next []byte, err error) {
	for index := range dst {
		if len(rem) < 9 {
			return index, rem, nil
		}

		var tag = rem[0]
		if tag <= 0x7f {
			dst[index] = int64(tag)
			rem = rem[1:]
			continue
		}

		if tag >= 0xe0 {
			dst[index] = int64(int8(tag))
			rem = rem[1:]
			continue
		}

		switch tag {
		case 0xcc:
			dst[index] = int64(rem[1])
			rem = rem[2:]
		case 0xcd:
			dst[index] = int64(binary.BigEndian.Uint16(rem[1:3]))
			rem = rem[3:]
		case 0xce:
			dst[index] = int64(binary.BigEndian.Uint32(rem[1:5]))
			rem = rem[5:]
		case 0xcf:
			var unsigned = binary.BigEndian.Uint64(rem[1:9])
			if unsigned > math.MaxInt64 {
				return index, rem[9:], ErrOverflow
			}

			dst[index] = int64(unsigned)
			rem = rem[9:]
		case 0xd0:
			dst[index] = int64(int8(rem[1]))
			rem = rem[2:]
		case 0xd1:
			dst[index] = int64(int16(binary.BigEndian.Uint16(rem[1:3])))
			rem = rem[3:]
		case 0xd2:
			dst[index] = int64(int32(binary.BigEndian.Uint32(rem[1:5])))
			rem = rem[5:]
		case 0xd3:
			dst[index] = int64(binary.BigEndian.Uint64(rem[1:9]))
			rem = rem[9:]
		default:
			return index, rem[1:], readTypeError(tag)
		}
	}
	return len(dst), rem, nil
}

func (r *Reader) decodeIntSlice(dst []int) (handled bool, err error) {
	var s = r.state
	if s == nil || s.err != nil || s.eof || s.hasTag || s.kind == readerKindGeneric {
		return false, nil
	}

	if s.kind == readerKindBytesBuffer {
		var (
			bb *bytes.Buffer
			ok bool
		)

		if bb, ok = s.reader.(*bytes.Buffer); !ok {
			return false, nil
		}

		return true, r.decodeIntSliceBuffer(bb, dst)
	}

	var (
		br *bytes.Reader
		ok bool
	)

	if br, ok = s.reader.(*bytes.Reader); !ok {
		return false, nil
	}

	return true, r.decodeIntSliceReader(br, dst)
}

func (r *Reader) decodeIntSliceBuffer(bb *bytes.Buffer, dst []int) (err error) {
	var (
		raw     = bb.Bytes()
		rem     = raw
		decoded int
	)

	if decoded, rem, err = decodeIntSliceFast(rem, dst); err != nil {
		_ = bb.Next(len(raw) - len(rem))
		return r.fail(err)
	}

	for index := decoded; index < len(dst); index++ {
		if len(rem) == 0 {
			_ = bb.Next(len(raw))
			r.state.eof = true
			return r.fail(r.sourceError("decode int64", io.EOF))
		}

		var tag = rem[0]
		rem = rem[1:]
		if tag <= 0x7f {
			dst[index] = int(tag)
			continue
		}

		if tag >= 0xe0 {
			dst[index] = int(int8(tag))
			continue
		}

		var (
			value int64
			step  int
		)

		if value, step, err = decodeTaggedInt64Bytes(tag, rem); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				_ = bb.Next(len(raw))
				r.state.eof = true
				return r.fail(r.sourceError("decode int64", io.ErrUnexpectedEOF))
			}

			_ = bb.Next(len(raw) - len(rem) + step)
			return r.fail(err)
		}

		rem = rem[step:]
		if int64(int(value)) != value {
			_ = bb.Next(len(raw) - len(rem))
			return r.fail(ErrOverflow)
		}

		dst[index] = int(value)
	}
	_ = bb.Next(len(raw) - len(rem))
	return nil
}

func (r *Reader) decodeIntSliceReader(br *bytes.Reader, dst []int) (err error) {
	var (
		buf     [256]byte
		n       int
		rem     []byte
		hasMore bool
		index   int
	)

	n, _ = br.Read(buf[:])
	rem = buf[:n]
	hasMore = br.Len() > 0
	for index < len(dst) {
		if len(rem) >= 9 {
			var decoded int
			if decoded, rem, err = decodeIntSliceFast(rem, dst[index:]); err != nil {
				if len(rem) > 0 {
					_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
				}

				return r.fail(err)
			}

			index += decoded
			if index == len(dst) {
				break
			}
		}

		if hasMore {
			var kept = copy(buf[:], rem)
			n, _ = br.Read(buf[kept:])
			rem = buf[:kept+n]
			hasMore = br.Len() > 0
			if len(rem) >= 9 {
				continue
			}
		}

		if len(rem) == 0 {
			r.state.eof = true
			return r.fail(r.sourceError("decode int64", io.EOF))
		}

		var tag = rem[0]
		rem = rem[1:]
		if tag <= 0x7f {
			dst[index] = int(tag)
			index++
			continue
		}

		if tag >= 0xe0 {
			dst[index] = int(int8(tag))
			index++
			continue
		}

		var (
			value int64
			step  int
		)

		if value, step, err = decodeTaggedInt64Bytes(tag, rem); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				r.state.eof = true
				return r.fail(r.sourceError("decode int64", io.ErrUnexpectedEOF))
			}

			rem = rem[step:]
			if len(rem) > 0 {
				_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
			}

			return r.fail(err)
		}

		rem = rem[step:]
		if int64(int(value)) != value {
			if len(rem) > 0 {
				_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
			}

			return r.fail(ErrOverflow)
		}

		dst[index] = int(value)
		index++
	}
	if len(rem) > 0 {
		_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
	}

	return nil
}

func decodeIntSliceFast(rem []byte, dst []int) (decoded int, next []byte, err error) {
	for index := range dst {
		if len(rem) < 9 {
			return index, rem, nil
		}

		var tag = rem[0]
		if tag <= 0x7f {
			dst[index] = int(tag)
			rem = rem[1:]
			continue
		}

		if tag >= 0xe0 {
			dst[index] = int(int8(tag))
			rem = rem[1:]
			continue
		}

		switch tag {
		case 0xcc:
			dst[index] = int(rem[1])
			rem = rem[2:]
		case 0xcd:
			dst[index] = int(binary.BigEndian.Uint16(rem[1:3]))
			rem = rem[3:]
		case 0xce:
			var value = int64(binary.BigEndian.Uint32(rem[1:5]))
			if int64(int(value)) != value {
				return index, rem[5:], ErrOverflow
			}

			dst[index] = int(value)
			rem = rem[5:]
		case 0xcf:
			var unsigned = binary.BigEndian.Uint64(rem[1:9])
			if unsigned > math.MaxInt64 {
				return index, rem[9:], ErrOverflow
			}

			var value = int64(unsigned)
			if int64(int(value)) != value {
				return index, rem[9:], ErrOverflow
			}

			dst[index] = int(value)
			rem = rem[9:]
		case 0xd0:
			dst[index] = int(int8(rem[1]))
			rem = rem[2:]
		case 0xd1:
			dst[index] = int(int16(binary.BigEndian.Uint16(rem[1:3])))
			rem = rem[3:]
		case 0xd2:
			var value = int64(int32(binary.BigEndian.Uint32(rem[1:5])))
			if int64(int(value)) != value {
				return index, rem[5:], ErrOverflow
			}

			dst[index] = int(value)
			rem = rem[5:]
		case 0xd3:
			var value = int64(binary.BigEndian.Uint64(rem[1:9]))
			if int64(int(value)) != value {
				return index, rem[9:], ErrOverflow
			}

			dst[index] = int(value)
			rem = rem[9:]
		default:
			return index, rem[1:], readTypeError(tag)
		}
	}
	return len(dst), rem, nil
}

func (r *Reader) decodeUint64Slice(dst []uint64) (handled bool, err error) {
	var s = r.state
	if s == nil || s.err != nil || s.eof || s.hasTag || s.kind == readerKindGeneric {
		return false, nil
	}

	if s.kind == readerKindBytesBuffer {
		var (
			bb *bytes.Buffer
			ok bool
		)

		if bb, ok = s.reader.(*bytes.Buffer); !ok {
			return false, nil
		}

		return true, r.decodeUint64SliceBuffer(bb, dst)
	}

	var (
		br *bytes.Reader
		ok bool
	)

	if br, ok = s.reader.(*bytes.Reader); !ok {
		return false, nil
	}

	return true, r.decodeUint64SliceReader(br, dst)
}

func (r *Reader) decodeUint64SliceBuffer(bb *bytes.Buffer, dst []uint64) (err error) {
	var (
		raw     = bb.Bytes()
		rem     = raw
		decoded int
	)

	if decoded, rem, err = decodeUint64SliceFast(rem, dst); err != nil {
		_ = bb.Next(len(raw) - len(rem))
		return r.fail(err)
	}

	for index := decoded; index < len(dst); index++ {
		if len(rem) == 0 {
			_ = bb.Next(len(raw))
			r.state.eof = true
			return r.fail(r.sourceError("decode uint64", io.EOF))
		}

		var tag = rem[0]
		rem = rem[1:]
		if tag <= 0x7f {
			dst[index] = uint64(tag)
			continue
		}

		if tag >= 0xe0 {
			_ = bb.Next(len(raw) - len(rem))
			return r.fail(ErrOverflow)
		}

		var (
			value uint64
			step  int
		)

		if value, step, err = decodeTaggedUint64Bytes(tag, rem); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				_ = bb.Next(len(raw))
				r.state.eof = true
				return r.fail(r.sourceError("decode uint64", io.ErrUnexpectedEOF))
			}

			_ = bb.Next(len(raw) - len(rem) + step)
			return r.fail(err)
		}

		rem = rem[step:]
		dst[index] = value
	}
	_ = bb.Next(len(raw) - len(rem))
	return nil
}

func (r *Reader) decodeUint64SliceReader(br *bytes.Reader, dst []uint64) (err error) {
	var (
		buf     [256]byte
		n       int
		rem     []byte
		hasMore bool
		index   int
	)

	n, _ = br.Read(buf[:])
	rem = buf[:n]
	hasMore = br.Len() > 0
	for index < len(dst) {
		if len(rem) >= 9 {
			var decoded int
			if decoded, rem, err = decodeUint64SliceFast(rem, dst[index:]); err != nil {
				if len(rem) > 0 {
					_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
				}

				return r.fail(err)
			}

			index += decoded
			if index == len(dst) {
				break
			}
		}

		if hasMore {
			var kept = copy(buf[:], rem)
			n, _ = br.Read(buf[kept:])
			rem = buf[:kept+n]
			hasMore = br.Len() > 0
			if len(rem) >= 9 {
				continue
			}
		}

		if len(rem) == 0 {
			r.state.eof = true
			return r.fail(r.sourceError("decode uint64", io.EOF))
		}

		var tag = rem[0]
		rem = rem[1:]
		if tag <= 0x7f {
			dst[index] = uint64(tag)
			index++
			continue
		}

		if tag >= 0xe0 {
			if len(rem) > 0 {
				_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
			}

			return r.fail(ErrOverflow)
		}

		var (
			value uint64
			step  int
		)

		if value, step, err = decodeTaggedUint64Bytes(tag, rem); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				r.state.eof = true
				return r.fail(r.sourceError("decode uint64", io.ErrUnexpectedEOF))
			}

			rem = rem[step:]
			if len(rem) > 0 {
				_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
			}

			return r.fail(err)
		}

		rem = rem[step:]
		dst[index] = value
		index++
	}
	if len(rem) > 0 {
		_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
	}

	return nil
}

func decodeUint64SliceFast(rem []byte, dst []uint64) (decoded int, next []byte, err error) {
	for index := range dst {
		if len(rem) < 9 {
			return index, rem, nil
		}

		var tag = rem[0]
		if tag <= 0x7f {
			dst[index] = uint64(tag)
			rem = rem[1:]
			continue
		}

		if tag >= 0xe0 {
			return index, rem[1:], ErrOverflow
		}

		switch tag {
		case 0xcc:
			dst[index] = uint64(rem[1])
			rem = rem[2:]
		case 0xcd:
			dst[index] = uint64(binary.BigEndian.Uint16(rem[1:3]))
			rem = rem[3:]
		case 0xce:
			dst[index] = uint64(binary.BigEndian.Uint32(rem[1:5]))
			rem = rem[5:]
		case 0xcf:
			dst[index] = binary.BigEndian.Uint64(rem[1:9])
			rem = rem[9:]
		case 0xd0:
			var signed = int8(rem[1])
			if signed < 0 {
				return index, rem[2:], ErrOverflow
			}

			dst[index] = uint64(signed)
			rem = rem[2:]
		case 0xd1:
			var signed = int16(binary.BigEndian.Uint16(rem[1:3]))
			if signed < 0 {
				return index, rem[3:], ErrOverflow
			}

			dst[index] = uint64(signed)
			rem = rem[3:]
		case 0xd2:
			var signed = int32(binary.BigEndian.Uint32(rem[1:5]))
			if signed < 0 {
				return index, rem[5:], ErrOverflow
			}

			dst[index] = uint64(signed)
			rem = rem[5:]
		case 0xd3:
			var signed = int64(binary.BigEndian.Uint64(rem[1:9]))
			if signed < 0 {
				return index, rem[9:], ErrOverflow
			}

			dst[index] = uint64(signed)
			rem = rem[9:]
		default:
			return index, rem[1:], readTypeError(tag)
		}
	}
	return len(dst), rem, nil
}

func (r *Reader) decodeFloat64Slice(dst []float64) (handled bool, err error) {
	var s = r.state
	if s == nil || s.err != nil || s.eof || s.hasTag || s.kind == readerKindGeneric {
		return false, nil
	}

	if s.kind == readerKindBytesBuffer {
		var (
			bb *bytes.Buffer
			ok bool
		)

		if bb, ok = s.reader.(*bytes.Buffer); !ok {
			return false, nil
		}

		return true, r.decodeFloat64SliceBuffer(bb, dst)
	}

	var (
		br *bytes.Reader
		ok bool
	)

	if br, ok = s.reader.(*bytes.Reader); !ok {
		return false, nil
	}

	return true, r.decodeFloat64SliceReader(br, dst)
}

func (r *Reader) decodeFloat64SliceBuffer(bb *bytes.Buffer, dst []float64) (err error) {
	var (
		raw     = bb.Bytes()
		rem     = raw
		decoded int
	)

	if decoded, rem, err = decodeFloat64SliceFast(rem, dst); err != nil {
		_ = bb.Next(len(raw) - len(rem))
		return r.fail(err)
	}

	for index := decoded; index < len(dst); index++ {
		if len(rem) == 0 {
			_ = bb.Next(len(raw))
			r.state.eof = true
			return r.fail(r.sourceError("decode float64", io.EOF))
		}

		var tag = rem[0]
		rem = rem[1:]
		switch tag {
		case 0xcb:
			if len(rem) < 8 {
				_ = bb.Next(len(raw))
				r.state.eof = true
				return r.fail(r.sourceError("decode float64", io.ErrUnexpectedEOF))
			}

			dst[index] = math.Float64frombits(binary.BigEndian.Uint64(rem[:8]))
			rem = rem[8:]
		case 0xca:
			if len(rem) < 4 {
				_ = bb.Next(len(raw))
				r.state.eof = true
				return r.fail(r.sourceError("decode float64", io.ErrUnexpectedEOF))
			}

			dst[index] = float64(math.Float32frombits(binary.BigEndian.Uint32(rem[:4])))
			rem = rem[4:]
		default:
			_ = bb.Next(len(raw) - len(rem))
			return r.fail(readTypeError(tag))
		}
	}
	_ = bb.Next(len(raw) - len(rem))
	return nil
}

func (r *Reader) decodeFloat64SliceReader(br *bytes.Reader, dst []float64) (err error) {
	var (
		buf     [256]byte
		n       int
		rem     []byte
		hasMore bool
		index   int
	)

	n, _ = br.Read(buf[:])
	rem = buf[:n]
	hasMore = br.Len() > 0
	for index < len(dst) {
		if len(rem) >= 9 {
			var decoded int
			if decoded, rem, err = decodeFloat64SliceFast(rem, dst[index:]); err != nil {
				if len(rem) > 0 {
					_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
				}

				return r.fail(err)
			}

			index += decoded
			if index == len(dst) {
				break
			}
		}

		if hasMore {
			var kept = copy(buf[:], rem)
			n, _ = br.Read(buf[kept:])
			rem = buf[:kept+n]
			hasMore = br.Len() > 0
			if len(rem) >= 9 {
				continue
			}
		}

		if len(rem) == 0 {
			r.state.eof = true
			return r.fail(r.sourceError("decode float64", io.EOF))
		}

		var tag = rem[0]
		rem = rem[1:]
		switch tag {
		case 0xcb:
			if len(rem) < 8 {
				r.state.eof = true
				return r.fail(r.sourceError("decode float64", io.ErrUnexpectedEOF))
			}

			dst[index] = math.Float64frombits(binary.BigEndian.Uint64(rem[:8]))
			rem = rem[8:]
		case 0xca:
			if len(rem) < 4 {
				r.state.eof = true
				return r.fail(r.sourceError("decode float64", io.ErrUnexpectedEOF))
			}

			dst[index] = float64(math.Float32frombits(binary.BigEndian.Uint32(rem[:4])))
			rem = rem[4:]
		default:
			if len(rem) > 0 {
				_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
			}

			return r.fail(readTypeError(tag))
		}

		index++
	}
	if len(rem) > 0 {
		_, _ = br.Seek(-int64(len(rem)), io.SeekCurrent)
	}

	return nil
}

func decodeFloat64SliceFast(rem []byte, dst []float64) (decoded int, next []byte, err error) {
	for index := range dst {
		if len(rem) < 9 {
			return index, rem, nil
		}

		var tag = rem[0]
		switch tag {
		case 0xcb:
			dst[index] = math.Float64frombits(binary.BigEndian.Uint64(rem[1:9]))
			rem = rem[9:]
		case 0xca:
			dst[index] = float64(math.Float32frombits(binary.BigEndian.Uint32(rem[1:5])))
			rem = rem[5:]
		default:
			return index, rem[1:], readTypeError(tag)
		}
	}
	return len(dst), rem, nil
}

func (r *Reader) decodeBoolSlice(dst []bool) (handled bool, err error) {
	var s = r.state
	if s == nil || s.err != nil || s.eof || s.hasTag || s.kind == readerKindGeneric {
		return false, nil
	}

	if s.kind == readerKindBytesBuffer {
		var (
			bb *bytes.Buffer
			ok bool
		)

		if bb, ok = s.reader.(*bytes.Buffer); !ok {
			return false, nil
		}

		return true, r.decodeBoolSliceBuffer(bb, dst)
	}

	var (
		br *bytes.Reader
		ok bool
	)

	if br, ok = s.reader.(*bytes.Reader); !ok {
		return false, nil
	}

	return true, r.decodeBoolSliceReader(br, dst)
}

func (r *Reader) decodeBoolSliceBuffer(bb *bytes.Buffer, dst []bool) (err error) {
	var (
		raw = bb.Bytes()
		pos int
	)

	for index := range dst {
		if pos >= len(raw) {
			_ = bb.Next(pos)
			r.state.eof = true
			return r.fail(r.sourceError("decode bool", io.EOF))
		}

		var tag = raw[pos]
		pos++
		switch tag {
		case 0xc2:
			dst[index] = false
		case 0xc3:
			dst[index] = true
		default:
			_ = bb.Next(pos)
			return r.fail(readTypeError(tag))
		}
	}
	_ = bb.Next(pos)
	return nil
}

func (r *Reader) decodeBoolSliceReader(br *bytes.Reader, dst []bool) (err error) {
	var (
		buf [256]byte
		pos int
		n   int
	)

	for index := range dst {
		if pos >= n && br.Len() > 0 {
			pos = 0
			n, _ = br.Read(buf[:])
		}

		if pos >= n {
			r.state.eof = true
			return r.fail(r.sourceError("decode bool", io.EOF))
		}

		var tag = buf[pos]
		pos++
		switch tag {
		case 0xc2:
			dst[index] = false
		case 0xc3:
			dst[index] = true
		default:
			if pos < n {
				_, _ = br.Seek(-int64(n-pos), io.SeekCurrent)
			}

			return r.fail(readTypeError(tag))
		}
	}
	if pos < n {
		_, _ = br.Seek(-int64(n-pos), io.SeekCurrent)
	}

	return nil
}

func (r *Reader) decodeStringSlice(dst []string) (handled bool, err error) {
	if len(dst) <= 1 {
		return false, nil
	}

	var s = r.state
	if s == nil || s.err != nil || s.eof || s.hasTag {
		return false, nil
	}

	if s.kind == readerKindGeneric {
		_, _, err = r.decodeStringSliceGeneric(dst, false, 0, false)
		return true, err
	}

	if s.kind == readerKindBytesBuffer {
		var (
			bb *bytes.Buffer
			ok bool
		)

		if bb, ok = s.reader.(*bytes.Buffer); !ok {
			return false, nil
		}

		return true, r.decodeStringSliceBuffer(bb, dst)
	}

	var (
		br *bytes.Reader
		ok bool
	)

	if br, ok = s.reader.(*bytes.Reader); !ok {
		return false, nil
	}

	return true, r.decodeStringSliceReader(br, dst)
}

func (r *Reader) decodeStringSliceBuffer(bb *bytes.Buffer, dst []string) (err error) {
	var (
		raw        = bb.Bytes()
		pos        int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringSlabSize]byte
		indices    [stringSlabBatch]int
		ends       [stringSlabBatch]uint16
		used       int
		pending    int
	)

	for index := range dst {
		var (
			span []byte
			step int
			ok   bool
		)

		if span, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if span, step, ok = decodeStr8BytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if span, pos, err = r.readStringSpanFromBuffer(bb, raw, pos, maxPayload); err != nil {
			return err
		}

		var size = len(span)
		if size == 0 {
			dst[index] = ""
			continue
		}

		if size > stringSlabMaxItem {
			dst[index] = string(span)
			continue
		}

		if pending == len(ends) || used+size > len(slabBuf) {
			flushStringSliceSlab(dst, slabBuf[:used], indices[:pending], ends[:pending], pending)
			used = 0
			pending = 0
		}

		copy(slabBuf[used:], span)
		used += size
		indices[pending] = index
		ends[pending] = uint16(used)
		pending++
	}
	if pending > 0 {
		flushStringSliceSlab(dst, slabBuf[:used], indices[:pending], ends[:pending], pending)
	}

	_ = bb.Next(pos)
	return nil
}

func (r *Reader) decodeStringSliceReader(br *bytes.Reader, dst []string) (err error) {
	var (
		buf        [256]byte
		pos        int
		n          int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringSlabSize]byte
		indices    [stringSlabBatch]int
		ends       [stringSlabBatch]uint16
		used       int
		pending    int
		hasMore    bool
	)

	n, _ = br.Read(buf[:])
	hasMore = br.Len() > 0
	for index := range dst {
		if hasMore && n-pos < 32 {
			pos, n = refillReaderBuf(br, &buf, pos, n)
			hasMore = br.Len() > 0
		}

		var (
			span []byte
			step int
			ok   bool
		)

		if span, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var size = len(span)
			if size == 0 {
				dst[index] = ""
				continue
			}

			if pending == len(ends) || used+size > len(slabBuf) {
				flushStringSliceSlab(dst, slabBuf[:used], indices[:pending], ends[:pending], pending)
				used = 0
				pending = 0
			}

			copy(slabBuf[used:], span)
			used += size
			indices[pending] = index
			ends[pending] = uint16(used)
			pending++
			continue
		}

		var length uint64
		if length, pos, n, err = r.readStringHeaderFromReaderBuf(br, &buf, pos, n, maxPayload); err != nil {
			return err
		}

		hasMore = br.Len() > 0
		if length == 0 {
			dst[index] = ""
			continue
		}

		if length > stringSlabMaxItem {
			if dst[index], pos, n, err = r.readStringBodyAllocFromReaderBuf(br, &buf, pos, n, length); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			continue
		}

		var size = int(length)
		if pending == len(ends) || used+size > len(slabBuf) {
			flushStringSliceSlab(dst, slabBuf[:used], indices[:pending], ends[:pending], pending)
			used = 0
			pending = 0
		}

		if pos, n, err = r.readStringBytesFromReaderBuf(br, &buf, pos, n, slabBuf[used:used+size]); err != nil {
			return err
		}

		hasMore = br.Len() > 0
		used += size
		indices[pending] = index
		ends[pending] = uint16(used)
		pending++
	}
	if pending > 0 {
		flushStringSliceSlab(dst, slabBuf[:used], indices[:pending], ends[:pending], pending)
	}

	rewindReaderBuf(br, pos, n)
	return nil
}

func (r *Reader) readCoalescedUint64(tag byte, extra int) (value uint64, nextTag byte, hasTag bool, err error) {
	var s = r.state
	switch tag {
	case 0xcc:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode uint64", s.scratch[:2], 1); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode uint64", s.scratch[:1], true); err != nil {
			return 0, 0, false, err
		}

		return uint64(s.scratch[0]), nextTag, hasTag, nil
	case 0xcd:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode uint64", s.scratch[:3], 2); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode uint64", s.scratch[:2], true); err != nil {
			return 0, 0, false, err
		}

		return uint64(binary.BigEndian.Uint16(s.scratch[:2])), nextTag, hasTag, nil
	case 0xce:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode uint64", s.scratch[:5], 4); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode uint64", s.scratch[:4], true); err != nil {
			return 0, 0, false, err
		}

		return uint64(binary.BigEndian.Uint32(s.scratch[:4])), nextTag, hasTag, nil
	case 0xcf:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode uint64", s.scratch[:9], 8); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode uint64", s.scratch[:8], true); err != nil {
			return 0, 0, false, err
		}

		return binary.BigEndian.Uint64(s.scratch[:8]), nextTag, hasTag, nil
	default:
		s.tag = tag
		s.hasTag = true
		value, err = r.DecodeUint64()
		return value, 0, false, err
	}
}

func (r *Reader) readCoalescedInt64(tag byte, extra int) (value int64, nextTag byte, hasTag bool, err error) {
	var s = r.state
	switch tag {
	case 0xcc:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode int64", s.scratch[:2], 1); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode int64", s.scratch[:1], true); err != nil {
			return 0, 0, false, err
		}

		return int64(s.scratch[0]), nextTag, hasTag, nil
	case 0xcd:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode int64", s.scratch[:3], 2); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode int64", s.scratch[:2], true); err != nil {
			return 0, 0, false, err
		}

		return int64(binary.BigEndian.Uint16(s.scratch[:2])), nextTag, hasTag, nil
	case 0xce:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode int64", s.scratch[:5], 4); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode int64", s.scratch[:4], true); err != nil {
			return 0, 0, false, err
		}

		return int64(binary.BigEndian.Uint32(s.scratch[:4])), nextTag, hasTag, nil
	case 0xcf:
		if err = r.readStreamBytes("decode int64", s.scratch[:8], true); err != nil {
			return 0, 0, false, err
		}

		var unsigned = binary.BigEndian.Uint64(s.scratch[:8])
		if unsigned > math.MaxInt64 {
			return 0, 0, false, r.fail(ErrOverflow)
		}

		return int64(unsigned), 0, false, nil
	case 0xd0:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode int64", s.scratch[:2], 1); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode int64", s.scratch[:1], true); err != nil {
			return 0, 0, false, err
		}

		return int64(int8(s.scratch[0])), nextTag, hasTag, nil
	case 0xd1:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode int64", s.scratch[:3], 2); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode int64", s.scratch[:2], true); err != nil {
			return 0, 0, false, err
		}

		return int64(int16(binary.BigEndian.Uint16(s.scratch[:2]))), nextTag, hasTag, nil
	case 0xd2:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode int64", s.scratch[:5], 4); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode int64", s.scratch[:4], true); err != nil {
			return 0, 0, false, err
		}

		return int64(int32(binary.BigEndian.Uint32(s.scratch[:4]))), nextTag, hasTag, nil
	case 0xd3:
		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode int64", s.scratch[:9], 8); err != nil {
				return 0, 0, false, err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode int64", s.scratch[:8], true); err != nil {
			return 0, 0, false, err
		}

		return int64(binary.BigEndian.Uint64(s.scratch[:8])), nextTag, hasTag, nil
	default:
		return 0, 0, false, r.fail(readTypeError(tag))
	}
}

func (r *Reader) readStreamBytes(operation string, dst []byte, started bool) (err error) {
	var s = r.state
	if !s.eof {
		var n int
		n, err = s.reader.Read(dst)
		if n == len(dst) && err == nil {
			return nil
		}

		return r.readStreamBytesSlow(operation, dst, started, n, err)
	}

	return r.readStreamBytesEOF(operation, started)
}

func (r *Reader) readStreamBytesSlow(operation string, dst []byte, started bool, n int, readErr error) (err error) {
	if _, err = r.readFullContinue(operation, dst, started, n, readErr); err != nil {
		return r.fail(err)
	}

	return nil
}

func (r *Reader) readStreamBytesEOF(operation string, started bool) (err error) {
	if started {
		return r.fail(r.sourceError(operation, io.ErrUnexpectedEOF))
	}

	return r.fail(r.sourceError(operation, io.EOF))
}

func (r *Reader) readStreamBytesWithNextTag(operation string, dst []byte, bodyLen int) (nextTag byte, err error) {
	var s = r.state
	if !s.eof {
		var n int
		n, err = s.reader.Read(dst)
		if n == len(dst) && err == nil {
			return dst[bodyLen], nil
		}

		return r.readStreamBytesWithNextTagSlow(operation, dst, bodyLen, n, err)
	}

	return 0, r.readStreamBytesEOF(operation, bodyLen > 0)
}

func (r *Reader) readStreamBytesWithNextTagSlow(operation string, dst []byte, bodyLen int, n int, readErr error) (nextTag byte, err error) {
	if n < bodyLen {
		if _, err = r.readFullContinue(operation, dst[:bodyLen], true, n, readErr); err != nil {
			return 0, r.fail(err)
		}

		if err = r.readStreamBytes(operation, dst[bodyLen:bodyLen+1], false); err != nil {
			return 0, err
		}

		return dst[bodyLen], nil
	}

	if n == len(dst) {
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				r.state.eof = true
				return dst[bodyLen], nil
			}

			return 0, r.fail(r.sourceError(operation, readErr))
		}

		return dst[bodyLen], nil
	}

	if readErr != nil {
		if errors.Is(readErr, io.EOF) {
			r.state.eof = true
			return 0, r.fail(r.sourceError(operation, io.EOF))
		}

		return 0, r.fail(r.sourceError(operation, readErr))
	}

	if err = r.readStreamBytes(operation, dst[bodyLen:bodyLen+1], false); err != nil {
		return 0, err
	}

	return dst[bodyLen], nil
}

func (r *Reader) decodeStringSliceGeneric(dst []string, hasTag bool, nextTag byte, trailingNext bool) (outTag byte, outHasTag bool, err error) {
	var (
		s          = r.state
		maxPayload = s.limits.MaxPayloadBytes
		slabBuf    = r.payloadBuffer(stringSlabSize)
		indices    [stringSlabBatch]int
		ends       [stringSlabBatch]uint16
		used       int
		pending    int
		lastIndex  = len(dst) - 1
	)

	for index := range dst {
		var tag byte
		if hasTag {
			tag = nextTag
			hasTag = false
		} else {
			if err = r.readStreamBytes("decode string", s.scratch[:1], true); err != nil {
				return 0, false, err
			}

			tag = s.scratch[0]
		}

		var length uint64
		if tag >= 0xa0 && tag <= 0xbf {
			length = uint64(tag & 0x1f)
		} else {
			switch tag {
			case 0xd9:
				if err = r.readStreamBytes("decode string", s.scratch[:1], true); err != nil {
					return 0, false, err
				}

				length = uint64(s.scratch[0])
			case 0xda:
				if err = r.readStreamBytes("decode string", s.scratch[:2], true); err != nil {
					return 0, false, err
				}

				length = uint64(binary.BigEndian.Uint16(s.scratch[:2]))
			case 0xdb:
				if err = r.readStreamBytes("decode string", s.scratch[:4], true); err != nil {
					return 0, false, err
				}

				length = uint64(binary.BigEndian.Uint32(s.scratch[:4]))
			default:
				return 0, false, r.fail(readTypeError(tag))
			}
		}

		if length > maxPayload {
			return 0, false, r.fail(ErrLimitExceeded)
		}

		if length > uint64(^uint(0)>>1) {
			return 0, false, r.fail(ErrOverflow)
		}

		if length == 0 {
			dst[index] = ""
			continue
		}

		if length > stringSlabMaxItem {
			var buf = make([]byte, int(length))
			if err = r.readStreamBytes("decode string", buf, true); err != nil {
				return 0, false, err
			}

			dst[index] = string(buf)
			continue
		}

		var (
			size  = int(length)
			extra int
		)

		if index < lastIndex || trailingNext {
			extra = 1
		}

		if pending == len(ends) || used+size+extra > len(slabBuf) {
			flushStringSliceSlab(dst, slabBuf[:used], indices[:pending], ends[:pending], pending)
			used = 0
			pending = 0
		}

		if err = r.readStreamBytes("decode string", slabBuf[used:used+size+extra], true); err != nil {
			return 0, false, err
		}

		used += size
		indices[pending] = index
		ends[pending] = uint16(used)
		pending++
		if extra == 1 {
			nextTag = slabBuf[used]
			hasTag = true
		}
	}
	if pending > 0 {
		flushStringSliceSlab(dst, slabBuf[:used], indices[:pending], ends[:pending], pending)
	}

	return nextTag, hasTag, nil
}

func flushStringSliceSlab(dst []string, slabBuf []byte, indices []int, ends []uint16, pending int) {
	var (
		slab  = string(slabBuf)
		start uint16
	)

	for slot := 0; slot < pending; slot++ {
		var end = ends[slot]
		dst[indices[slot]] = slab[start:end]
		start = end
	}
}

func decodeTaggedInt64Bytes(tag byte, raw []byte) (value int64, step int, err error) {
	switch tag {
	case 0xcc:
		if len(raw) < 1 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return int64(raw[0]), 1, nil
	case 0xcd:
		if len(raw) < 2 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return int64(binary.BigEndian.Uint16(raw[:2])), 2, nil
	case 0xce:
		if len(raw) < 4 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return int64(binary.BigEndian.Uint32(raw[:4])), 4, nil
	case 0xcf:
		if len(raw) < 8 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		var unsigned = binary.BigEndian.Uint64(raw[:8])
		if unsigned > math.MaxInt64 {
			return 0, 8, ErrOverflow
		}

		return int64(unsigned), 8, nil
	case 0xd0:
		if len(raw) < 1 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return int64(int8(raw[0])), 1, nil
	case 0xd1:
		if len(raw) < 2 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return int64(int16(binary.BigEndian.Uint16(raw[:2]))), 2, nil
	case 0xd2:
		if len(raw) < 4 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return int64(int32(binary.BigEndian.Uint32(raw[:4]))), 4, nil
	case 0xd3:
		if len(raw) < 8 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return int64(binary.BigEndian.Uint64(raw[:8])), 8, nil
	default:
		return 0, 0, readTypeError(tag)
	}
}

func decodeTaggedUint64Bytes(tag byte, raw []byte) (value uint64, step int, err error) {
	switch tag {
	case 0xcc:
		if len(raw) < 1 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return uint64(raw[0]), 1, nil
	case 0xcd:
		if len(raw) < 2 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return uint64(binary.BigEndian.Uint16(raw[:2])), 2, nil
	case 0xce:
		if len(raw) < 4 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return uint64(binary.BigEndian.Uint32(raw[:4])), 4, nil
	case 0xcf:
		if len(raw) < 8 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return binary.BigEndian.Uint64(raw[:8]), 8, nil
	case 0xd0:
		if len(raw) < 1 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		var signed = int8(raw[0])
		if signed < 0 {
			return 0, 1, ErrOverflow
		}

		return uint64(signed), 1, nil
	case 0xd1:
		if len(raw) < 2 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		var signed = int16(binary.BigEndian.Uint16(raw[:2]))
		if signed < 0 {
			return 0, 2, ErrOverflow
		}

		return uint64(signed), 2, nil
	case 0xd2:
		if len(raw) < 4 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		var signed = int32(binary.BigEndian.Uint32(raw[:4]))
		if signed < 0 {
			return 0, 4, ErrOverflow
		}

		return uint64(signed), 4, nil
	case 0xd3:
		if len(raw) < 8 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		var signed = int64(binary.BigEndian.Uint64(raw[:8]))
		if signed < 0 {
			return 0, 8, ErrOverflow
		}

		return uint64(signed), 8, nil
	default:
		return 0, 0, readTypeError(tag)
	}
}

func decodeStringHeaderBytes(tag byte, raw []byte) (length uint64, step int, err error) {
	switch tag {
	case 0xd9:
		if len(raw) < 1 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return uint64(raw[0]), 1, nil
	case 0xda:
		if len(raw) < 2 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return uint64(binary.BigEndian.Uint16(raw[:2])), 2, nil
	case 0xdb:
		if len(raw) < 4 {
			return 0, 0, io.ErrUnexpectedEOF
		}

		return uint64(binary.BigEndian.Uint32(raw[:4])), 4, nil
	default:
		return 0, 0, readTypeError(tag)
	}
}

func (r *Reader) canBatchGeneric() (ok bool) {
	var s = r.state
	return s != nil && s.err == nil && !s.eof && !s.hasTag && s.kind == readerKindGeneric && s.reader != nil
}

func (r *Reader) readStringHeaderGeneric(tag byte, maxPayload uint64) (length uint64, err error) {
	var s = r.state
	switch tag {
	case 0xd9:
		if err = r.readStreamBytes("decode string", s.scratch[:1], true); err != nil {
			return 0, err
		}

		length = uint64(s.scratch[0])
	case 0xda:
		if err = r.readStreamBytes("decode string", s.scratch[:2], true); err != nil {
			return 0, err
		}

		length = uint64(binary.BigEndian.Uint16(s.scratch[:2]))
	case 0xdb:
		if err = r.readStreamBytes("decode string", s.scratch[:4], true); err != nil {
			return 0, err
		}

		length = uint64(binary.BigEndian.Uint32(s.scratch[:4]))
	default:
		return 0, r.fail(readTypeError(tag))
	}

	if length > maxPayload {
		return 0, r.fail(ErrLimitExceeded)
	}

	if length > uint64(^uint(0)>>1) {
		return 0, r.fail(ErrOverflow)
	}

	return length, nil
}

func (r *Reader) batchSource() (bb *bytes.Buffer, br *bytes.Reader, ok bool) {
	var s = r.state
	if s == nil || s.err != nil || s.eof || s.hasTag || s.kind == readerKindGeneric {
		return nil, nil, false
	}

	if s.kind == readerKindBytesBuffer {
		if bb, ok = s.reader.(*bytes.Buffer); !ok {
			return nil, nil, false
		}

		return bb, nil, true
	}

	if br, ok = s.reader.(*bytes.Reader); !ok {
		return nil, nil, false
	}

	return nil, br, true
}

func refillReaderBuf(br *bytes.Reader, buf *[256]byte, pos int, n int) (nextPos int, nextN int) {
	if pos < n {
		copy(buf[:], buf[pos:n])
		n -= pos
	} else {
		n = 0
	}

	var read int
	read, _ = br.Read(buf[n:])
	return 0, n + read
}

func rewindReaderBuf(br *bytes.Reader, pos int, n int) {
	if pos < n {
		_, _ = br.Seek(-int64(n-pos), io.SeekCurrent)
	}
}

func decodeFixstrFast(raw []byte, maxPayload uint64) (value string, step int, ok bool) {
	if len(raw) == 0 {
		return "", 0, false
	}

	var tag = raw[0]
	if tag < 0xa0 || tag > 0xbf {
		return "", 0, false
	}

	var length = int(tag & 0x1f)
	if uint64(length) > maxPayload || len(raw)-1 < length {
		return "", 0, false
	}

	return string(raw[1 : 1+length]), 1 + length, true
}

func decodeFixstrBytesFast(raw []byte, maxPayload uint64) (value []byte, step int, ok bool) {
	if len(raw) == 0 {
		return nil, 0, false
	}

	var tag = raw[0]
	if tag < 0xa0 || tag > 0xbf {
		return nil, 0, false
	}

	var length = int(tag & 0x1f)
	if uint64(length) > maxPayload || len(raw)-1 < length {
		return nil, 0, false
	}

	return raw[1 : 1+length], 1 + length, true
}

func decodeStr8BytesFast(raw []byte, maxPayload uint64) (value []byte, step int, ok bool) {
	if len(raw) < 2 || raw[0] != 0xd9 {
		return nil, 0, false
	}

	var length = int(raw[1])
	if uint64(length) > maxPayload || len(raw)-2 < length {
		return nil, 0, false
	}

	return raw[2 : 2+length], 2 + length, true
}

func decodeMapHeaderFast(raw []byte) (count uint32, step int, ok bool) {
	if len(raw) == 0 {
		return 0, 0, false
	}

	var tag = raw[0]
	if tag >= 0x80 && tag <= 0x8f {
		return uint32(tag & 0x0f), 1, true
	}

	if tag == 0xde && len(raw) >= 3 {
		return uint32(binary.BigEndian.Uint16(raw[1:3])), 3, true
	}

	if tag == 0xdf && len(raw) >= 5 {
		return binary.BigEndian.Uint32(raw[1:5]), 5, true
	}

	return 0, 0, false
}

func decodeArrayHeaderFast(raw []byte) (count uint32, step int, ok bool) {
	if len(raw) == 0 {
		return 0, 0, false
	}

	var tag = raw[0]
	if tag >= 0x90 && tag <= 0x9f {
		return uint32(tag & 0x0f), 1, true
	}

	if tag == 0xdc && len(raw) >= 3 {
		return uint32(binary.BigEndian.Uint16(raw[1:3])), 3, true
	}

	if tag == 0xdd && len(raw) >= 5 {
		return binary.BigEndian.Uint32(raw[1:5]), 5, true
	}

	return 0, 0, false
}

func decodeUint64Fast(raw []byte) (value uint64, step int, ok bool) {
	if len(raw) == 0 {
		return 0, 0, false
	}

	var tag = raw[0]
	if tag <= 0x7f {
		return uint64(tag), 1, true
	}

	return decodeTaggedUint64Fast(tag, raw[1:])
}

func decodeTaggedUint64Fast(tag byte, raw []byte) (value uint64, step int, ok bool) {
	switch tag {
	case 0xcc:
		if len(raw) >= 1 {
			return uint64(raw[0]), 2, true
		}
	case 0xcd:
		if len(raw) >= 2 {
			return uint64(binary.BigEndian.Uint16(raw[:2])), 3, true
		}
	case 0xce:
		if len(raw) >= 4 {
			return uint64(binary.BigEndian.Uint32(raw[:4])), 5, true
		}
	case 0xcf:
		if len(raw) >= 8 {
			return binary.BigEndian.Uint64(raw[:8]), 9, true
		}
	}
	return 0, 0, false
}

func decodeInt64Fast(raw []byte) (value int64, step int, ok bool) {
	if len(raw) == 0 {
		return 0, 0, false
	}

	var tag = raw[0]
	if tag <= 0x7f {
		return int64(tag), 1, true
	}

	if tag >= 0xe0 {
		return int64(int8(tag)), 1, true
	}

	if tag >= 0xd0 && tag <= 0xd3 {
		return decodeTaggedSignedInt64Fast(tag, raw[1:])
	}

	if tag >= 0xcc && tag <= 0xce {
		var unsigned uint64
		if unsigned, step, ok = decodeTaggedUint64Fast(tag, raw[1:]); ok {
			return int64(unsigned), step, true
		}
	}

	return 0, 0, false
}

func decodeTaggedSignedInt64Fast(tag byte, raw []byte) (value int64, step int, ok bool) {
	switch tag {
	case 0xd0:
		if len(raw) >= 1 {
			return int64(int8(raw[0])), 2, true
		}
	case 0xd1:
		if len(raw) >= 2 {
			return int64(int16(binary.BigEndian.Uint16(raw[:2]))), 3, true
		}
	case 0xd2:
		if len(raw) >= 4 {
			return int64(int32(binary.BigEndian.Uint32(raw[:4]))), 5, true
		}
	case 0xd3:
		if len(raw) >= 8 {
			return int64(binary.BigEndian.Uint64(raw[:8])), 9, true
		}
	}
	return 0, 0, false
}

func (r *Reader) readNullableBytes(dst []byte) (value []byte, isNil bool, err error) {
	var (
		s   = r.state
		tag byte
	)

	if s != nil && s.err == nil && !s.eof && !s.hasTag && s.reader != nil && s.kind == readerKindGeneric {
		var n int
		n, err = s.reader.Read(s.scratch[:1])
		if n == 1 && err == nil {
			tag = s.scratch[0]
			if tag == 0xc0 {
				return nil, true, nil
			}

			if tag == 0xc4 {
				n, err = s.reader.Read(s.scratch[1:2])
				if n == 1 && err == nil {
					var length = uint64(s.scratch[1])
					if length > s.limits.MaxPayloadBytes {
						return nil, false, r.fail(ErrLimitExceeded)
					}

					if length == 0 {
						if dst != nil {
							return dst[:0], false, nil
						}

						return make([]byte, 0), false, nil
					}

					if dst != nil && length <= uint64(cap(dst)) {
						value = dst[:int(length)]
					} else {
						value = make([]byte, int(length))
					}

					n, err = s.reader.Read(value)
					if n == int(length) && err == nil {
						return value, false, nil
					}

					if _, err = r.readFullContinue("decode reflected bytes", value, true, n, err); err != nil {
						return nil, false, r.fail(err)
					}

					return value, false, nil
				}

				if _, err = r.readFullContinue("decode reflected bytes", s.scratch[1:2], true, n, err); err != nil {
					return nil, false, r.fail(err)
				}

				return r.readNullableBytesPayload(uint64(s.scratch[1]), dst)
			}

			return r.readNullableBytesTagged(tag, dst)
		}

		if _, err = r.readFullContinue("decode reflected bytes", s.scratch[:1], false, n, err); err != nil {
			return nil, false, r.fail(err)
		}

		return r.readNullableBytesTagged(s.scratch[0], dst)
	}

	if tag, err = r.readTag("decode reflected bytes"); err != nil {
		return nil, false, err
	}

	return r.readNullableBytesTagged(tag, dst)
}

func (r *Reader) readNullableBytesTagged(tag byte, dst []byte) (value []byte, isNil bool, err error) {
	if tag == 0xc0 {
		return nil, true, nil
	}

	var length uint64
	switch tag {
	case 0xc4:
		if err = r.readScalarBody("decode reflected bytes", 2); err != nil {
			return nil, false, err
		}

		length = uint64(r.state.scratch[1])
	case 0xc5:
		if err = r.readScalarBody("decode reflected bytes", 3); err != nil {
			return nil, false, err
		}

		length = uint64(binary.BigEndian.Uint16(r.state.scratch[1:3]))
	case 0xc6:
		if err = r.readScalarBody("decode reflected bytes", 5); err != nil {
			return nil, false, err
		}

		length = uint64(binary.BigEndian.Uint32(r.state.scratch[1:5]))
	default:
		return nil, false, r.fail(readTypeError(tag))
	}

	return r.readNullableBytesPayload(length, dst)
}

func (r *Reader) readNullableBytesPayload(length uint64, dst []byte) (value []byte, isNil bool, err error) {
	if length > r.state.limits.MaxPayloadBytes {
		return nil, false, r.fail(ErrLimitExceeded)
	}

	if length > uint64(^uint(0)>>1) {
		return nil, false, r.fail(ErrOverflow)
	}

	if length == 0 {
		if dst != nil {
			return dst[:0], false, nil
		}

		return make([]byte, 0), false, nil
	}

	var s = r.state
	if s.eof {
		return nil, false, r.fail(r.sourceError("decode reflected bytes", io.ErrUnexpectedEOF))
	}

	if !s.hasTag && s.kind != readerKindGeneric {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok {
				if uint64(br.Len()) < length {
					_, _ = br.Seek(0, io.SeekEnd)
					s.eof = true
					return nil, false, r.fail(r.sourceError("decode reflected bytes", io.ErrUnexpectedEOF))
				}

				value = r.payloadTarget(false, int(length), dst)
				_, _ = br.Read(value)
				return value, false, nil
			}
		} else if bb, ok := s.reader.(*bytes.Buffer); ok {
			if uint64(bb.Len()) < length {
				_ = bb.Next(bb.Len())
				s.eof = true
				return nil, false, r.fail(r.sourceError("decode reflected bytes", io.ErrUnexpectedEOF))
			}

			value = r.payloadTarget(false, int(length), dst)
			_, _ = bb.Read(value)
			return value, false, nil
		}
	}

	if dst != nil && length <= uint64(cap(dst)) {
		value = dst[:int(length)]
	} else if length <= payloadBufferSize {
		value = make([]byte, int(length))
	} else {
		if value, err = r.readStreamingPayload("decode reflected bytes", int(length)); err != nil {
			return nil, false, err
		}

		return value, false, nil
	}

	for remaining := value; len(remaining) > 0; {
		var chunk = remaining
		if len(chunk) > payloadBufferSize {
			chunk = chunk[:payloadBufferSize]
		}

		if _, err = r.readFull("decode reflected bytes", chunk, true); err != nil {
			return nil, false, r.fail(err)
		}

		remaining = remaining[len(chunk):]
	}
	return value, false, nil
}

func flushStringMapSlab[V any](dst map[string]V, slabBuf []byte, keyEnds []uint16, values []V, pending int) {
	if len(slabBuf) == 0 {
		for slot := 0; slot < pending; slot++ {
			dst[""] = values[slot]
		}
		return
	}

	var (
		slab  = string(slabBuf)
		start uint16
	)

	for slot := 0; slot < pending; slot++ {
		var (
			end = keyEnds[slot]
			key string
		)

		if end > start {
			key = slab[start:end]
		}

		dst[key] = values[slot]
		start = end
	}
}

func flushStringMapStringSlab(dst map[string]string, slabBuf []byte, keyEnds []uint16, valEnds []uint16, pending int) {
	if len(slabBuf) == 0 {
		for slot := 0; slot < pending; slot++ {
			dst[""] = ""
		}
		return
	}

	var (
		slab  = string(slabBuf)
		start uint16
	)

	for slot := 0; slot < pending; slot++ {
		var (
			kEnd = keyEnds[slot]
			vEnd = valEnds[slot]
			key  string
			val  string
		)

		if kEnd > start {
			key = slab[start:kEnd]
		}

		if vEnd > kEnd {
			val = slab[kEnd:vEnd]
		}

		dst[key] = val
		start = vEnd
	}
}

func flushStringMapStringSlabWithKey(dst map[string]string, slabBuf []byte, keyEnds []uint16, valEnds []uint16, pending int, keyStart int) (key string) {
	if len(slabBuf) == 0 {
		for slot := 0; slot < pending; slot++ {
			dst[""] = ""
		}
		return ""
	}

	var (
		slab  = string(slabBuf)
		start uint16
	)

	for slot := 0; slot < pending; slot++ {
		var (
			kEnd = keyEnds[slot]
			vEnd = valEnds[slot]
			k    string
			v    string
		)

		if kEnd > start {
			k = slab[start:kEnd]
		}

		if vEnd > kEnd {
			v = slab[kEnd:vEnd]
		}

		dst[k] = v
		start = vEnd
	}
	if len(slab) > keyStart {
		key = slab[keyStart:]
	}

	return key
}

func (r *Reader) readStringSpanFromBuffer(bb *bytes.Buffer, raw []byte, pos int, maxPayload uint64) (span []byte, nextPos int, err error) {
	if pos >= len(raw) {
		_ = bb.Next(pos)
		r.state.eof = true
		return nil, pos, r.fail(r.sourceError("decode string", io.EOF))
	}

	var (
		tag    = raw[pos]
		length uint64
		step   int
	)

	pos++
	if tag >= 0xa0 && tag <= 0xbf {
		length = uint64(tag & 0x1f)
	} else {
		if length, step, err = decodeStringHeaderBytes(tag, raw[pos:]); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				_ = bb.Next(len(raw))
				r.state.eof = true
				return nil, len(raw), r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
			}

			_ = bb.Next(pos)
			return nil, pos, r.fail(err)
		}

		pos += step
	}

	if length > maxPayload {
		_ = bb.Next(pos)
		return nil, pos, r.fail(ErrLimitExceeded)
	}

	if length > uint64(^uint(0)>>1) {
		_ = bb.Next(pos)
		return nil, pos, r.fail(ErrOverflow)
	}

	if length == 0 {
		return nil, pos, nil
	}

	if uint64(len(raw)-pos) < length {
		_ = bb.Next(len(raw))
		r.state.eof = true
		return nil, len(raw), r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
	}

	var size = int(length)
	return raw[pos : pos+size], pos + size, nil
}

func (r *Reader) readStringHeaderFromReaderBuf(br *bytes.Reader, buf *[256]byte, pos int, n int, maxPayload uint64) (length uint64, nextPos int, nextN int, err error) {
	if n-pos < 5 && br.Len() > 0 {
		pos, n = refillReaderBuf(br, buf, pos, n)
	}

	if pos >= n {
		r.state.eof = true
		return 0, pos, n, r.fail(r.sourceError("decode string", io.EOF))
	}

	var (
		tag  = buf[pos]
		step int
	)

	pos++
	if tag >= 0xa0 && tag <= 0xbf {
		length = uint64(tag & 0x1f)
	} else {
		if length, step, err = decodeStringHeaderBytes(tag, buf[pos:n]); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				r.state.eof = true
				return 0, pos, n, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
			}

			rewindReaderBuf(br, pos, n)
			return 0, pos, n, r.fail(err)
		}

		pos += step
	}

	if length > maxPayload {
		rewindReaderBuf(br, pos, n)
		return 0, pos, n, r.fail(ErrLimitExceeded)
	}

	if length > uint64(^uint(0)>>1) {
		rewindReaderBuf(br, pos, n)
		return 0, pos, n, r.fail(ErrOverflow)
	}

	return length, pos, n, nil
}

func (r *Reader) readStringBytesFromReaderBuf(br *bytes.Reader, buf *[256]byte, pos int, n int, dst []byte) (nextPos int, nextN int, err error) {
	var (
		size  = len(dst)
		avail = n - pos
	)

	if avail >= size {
		copy(dst, buf[pos:pos+size])
		return pos + size, n, nil
	}

	if uint64(br.Len()) < uint64(size-avail) {
		_, _ = br.Seek(0, io.SeekEnd)
		r.state.eof = true
		return 0, 0, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
	}

	if avail > 0 {
		copy(dst[:avail], buf[pos:n])
	}

	_, _ = br.Read(dst[avail:])
	return 0, 0, nil
}

func (r *Reader) readStringBodyAllocFromReaderBuf(br *bytes.Reader, buf *[256]byte, pos int, n int, length uint64) (value string, nextPos int, nextN int, err error) {
	rewindReaderBuf(br, pos, n)
	if uint64(br.Len()) < length {
		_, _ = br.Seek(0, io.SeekEnd)
		r.state.eof = true
		return "", 0, 0, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
	}

	var tmp []byte
	if length <= payloadBufferSize {
		tmp = r.payloadBuffer(int(length))
	} else {
		tmp = make([]byte, int(length))
	}

	_, _ = br.Read(tmp)
	return string(tmp), 0, 0, nil
}

func (r *Reader) decodeMapStringInt(dst map[string]int, count uint32) (handled bool, err error) {
	if count <= 1 {
		return false, nil
	}

	var (
		bb *bytes.Buffer
		br *bytes.Reader
		ok bool
	)

	if bb, br, ok = r.batchSource(); !ok {
		if r.canBatchGeneric() {
			return true, r.decodeMapStringIntGeneric(dst, count)
		}

		return false, nil
	}

	if bb != nil {
		return true, r.decodeMapStringIntBuffer(bb, dst, count)
	}

	return true, r.decodeMapStringIntReader(br, dst, count)
}

func (r *Reader) decodeMapStringIntGeneric(dst map[string]int, count uint32) (err error) {
	var (
		s          = r.state
		maxPayload = s.limits.MaxPayloadBytes
		slabBuf    = r.payloadBuffer(stringMapSlabSize)
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]int
		used       int
		pending    int
	)

	for index := uint32(0); index < count; index++ {
		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		var (
			keyTag        byte
			valTag        byte
			outlierKey    string
			hasOutlierKey bool
			keyLen        uint64
		)

		if err = r.readStreamBytes("decode string", s.scratch[:1], false); err != nil {
			return err
		}

		keyTag = s.scratch[0]
		if keyTag >= 0xa0 && keyTag <= 0xbf {
			keyLen = uint64(keyTag & 0x1f)
			if keyLen > maxPayload {
				return r.fail(ErrLimitExceeded)
			}
		} else if keyLen, err = r.readStringHeaderGeneric(keyTag, maxPayload); err != nil {
			return err
		}

		if keyLen > stringSlabMaxItem {
			var buf = make([]byte, int(keyLen))
			if err = r.readStreamBytes("decode string", buf, true); err != nil {
				return err
			}

			outlierKey = string(buf)
			hasOutlierKey = true
			if err = r.readStreamBytes("decode int64", s.scratch[:1], false); err != nil {
				return err
			}

			valTag = s.scratch[0]
		} else {
			var keySize = int(keyLen)
			if used+keySize+1 > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if valTag, err = r.readStreamBytesWithNextTag("decode string", slabBuf[used:used+keySize+1], keySize); err != nil {
				return err
			}

			used += keySize
		}

		var value int64
		if valTag <= 0x7f {
			value = int64(valTag)
		} else if valTag >= 0xe0 {
			value = int64(int8(valTag))
		} else if value, _, _, err = r.readCoalescedInt64(valTag, 0); err != nil {
			return err
		}

		if int64(int(value)) != value {
			return r.fail(ErrOverflow)
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = int(value)
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = int(value)
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	return nil
}

func (r *Reader) decodeMapStringIntBuffer(bb *bytes.Buffer, dst map[string]int, count uint32) (err error) {
	var (
		raw        = bb.Bytes()
		pos        int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]int
		used       int
		pending    int
	)

	for index := uint32(0); index < count; index++ {
		var (
			keySpan []byte
			value   int64
			step    int
			ok      bool
			valueOK bool
		)

		if keySpan, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, step, ok = decodeStr8BytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, pos, err = r.readStringSpanFromBuffer(bb, raw, pos, maxPayload); err != nil {
			return err
		}

		if pos < len(raw) {
			var tag = raw[pos]
			if tag <= 0x7f {
				value = int64(tag)
				pos++
				valueOK = true
			} else if tag >= 0xe0 {
				value = int64(int8(tag))
				pos++
				valueOK = true
			} else {
				switch tag {
				case 0xcc:
					if len(raw)-pos >= 2 {
						value = int64(raw[pos+1])
						pos += 2
						valueOK = true
					}
				case 0xcd:
					if len(raw)-pos >= 3 {
						value = int64(binary.BigEndian.Uint16(raw[pos+1 : pos+3]))
						pos += 3
						valueOK = true
					}
				case 0xce:
					if len(raw)-pos >= 5 {
						value = int64(binary.BigEndian.Uint32(raw[pos+1 : pos+5]))
						pos += 5
						valueOK = true
					}
				case 0xd0:
					if len(raw)-pos >= 2 {
						value = int64(int8(raw[pos+1]))
						pos += 2
						valueOK = true
					}
				case 0xd1:
					if len(raw)-pos >= 3 {
						value = int64(int16(binary.BigEndian.Uint16(raw[pos+1 : pos+3])))
						pos += 3
						valueOK = true
					}
				case 0xd2:
					if len(raw)-pos >= 5 {
						value = int64(int32(binary.BigEndian.Uint32(raw[pos+1 : pos+5])))
						pos += 5
						valueOK = true
					}
				case 0xd3:
					if len(raw)-pos >= 9 {
						value = int64(binary.BigEndian.Uint64(raw[pos+1 : pos+9]))
						pos += 9
						valueOK = true
					}
				}
			}
		}

		if !valueOK {
			if value, pos, err = r.decodeInt64FromBuffer(bb, raw, pos); err != nil {
				return err
			}
		}

		if int64(int(value)) != value {
			_ = bb.Next(pos)
			return r.fail(ErrOverflow)
		}

		var keySize = len(keySpan)
		if keySize > stringSlabMaxItem {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[string(keySpan)] = int(value)
			continue
		}

		if pending == len(keyEnds) || used+keySize > len(slabBuf) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySize > 0 {
			copy(slabBuf[used:], keySpan)
			used += keySize
		}

		keyEnds[pending] = uint16(used)
		values[pending] = int(value)
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	_ = bb.Next(pos)
	return nil
}

func (r *Reader) decodeMapStringIntReader(br *bytes.Reader, dst map[string]int, count uint32) (err error) {
	var (
		buf        [256]byte
		pos        int
		n          int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]int
		used       int
		pending    int
		hasMore    bool
	)

	n, _ = br.Read(buf[:])
	hasMore = br.Len() > 0
	for index := uint32(0); index < count; index++ {
		if hasMore && n-pos < 48 {
			pos, n = refillReaderBuf(br, &buf, pos, n)
			hasMore = br.Len() > 0
		}

		var (
			keySpan       []byte
			outlierKey    string
			hasOutlierKey bool
			value         int64
			step          int
			ok            bool
			valueOK       bool
		)

		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySpan, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var keySize = len(keySpan)
			if used+keySize > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if keySize > 0 {
				copy(slabBuf[used:], keySpan)
				used += keySize
			}
		} else {
			var keyLen uint64
			if keyLen, pos, n, err = r.readStringHeaderFromReaderBuf(br, &buf, pos, n, maxPayload); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			if keyLen > stringSlabMaxItem {
				if outlierKey, pos, n, err = r.readStringBodyAllocFromReaderBuf(br, &buf, pos, n, keyLen); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				hasOutlierKey = true
			} else if keyLen > 0 {
				var keySize = int(keyLen)
				if used+keySize > len(slabBuf) {
					flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
					used = 0
					pending = 0
				}

				if pos, n, err = r.readStringBytesFromReaderBuf(br, &buf, pos, n, slabBuf[used:used+keySize]); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				used += keySize
			}
		}

		if pos < n {
			var tag = buf[pos]
			if tag <= 0x7f {
				value = int64(tag)
				pos++
				valueOK = true
			} else if tag >= 0xe0 {
				value = int64(int8(tag))
				pos++
				valueOK = true
			} else {
				switch tag {
				case 0xcc:
					if n-pos >= 2 {
						value = int64(buf[pos+1])
						pos += 2
						valueOK = true
					}
				case 0xcd:
					if n-pos >= 3 {
						value = int64(binary.BigEndian.Uint16(buf[pos+1 : pos+3]))
						pos += 3
						valueOK = true
					}
				case 0xce:
					if n-pos >= 5 {
						value = int64(binary.BigEndian.Uint32(buf[pos+1 : pos+5]))
						pos += 5
						valueOK = true
					}
				case 0xd0:
					if n-pos >= 2 {
						value = int64(int8(buf[pos+1]))
						pos += 2
						valueOK = true
					}
				case 0xd1:
					if n-pos >= 3 {
						value = int64(int16(binary.BigEndian.Uint16(buf[pos+1 : pos+3])))
						pos += 3
						valueOK = true
					}
				case 0xd2:
					if n-pos >= 5 {
						value = int64(int32(binary.BigEndian.Uint32(buf[pos+1 : pos+5])))
						pos += 5
						valueOK = true
					}
				case 0xd3:
					if n-pos >= 9 {
						value = int64(binary.BigEndian.Uint64(buf[pos+1 : pos+9]))
						pos += 9
						valueOK = true
					}
				}
			}
		}

		if !valueOK {
			if value, pos, n, err = r.decodeInt64FromReaderBuf(br, &buf, pos, n); err != nil {
				return err
			}

			hasMore = br.Len() > 0
		}

		if int64(int(value)) != value {
			rewindReaderBuf(br, pos, n)
			return r.fail(ErrOverflow)
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = int(value)
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = int(value)
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	rewindReaderBuf(br, pos, n)
	return nil
}

func (r *Reader) decodeMapStringInt64(dst map[string]int64, count uint32) (handled bool, err error) {
	if count <= 1 {
		return false, nil
	}

	var (
		bb *bytes.Buffer
		br *bytes.Reader
		ok bool
	)

	if bb, br, ok = r.batchSource(); !ok {
		if r.canBatchGeneric() {
			return true, r.decodeMapStringInt64Generic(dst, count)
		}

		return false, nil
	}

	if bb != nil {
		return true, r.decodeMapStringInt64Buffer(bb, dst, count)
	}

	return true, r.decodeMapStringInt64Reader(br, dst, count)
}

func (r *Reader) decodeMapStringInt64Generic(dst map[string]int64, count uint32) (err error) {
	var (
		s          = r.state
		maxPayload = s.limits.MaxPayloadBytes
		slabBuf    = r.payloadBuffer(stringMapSlabSize)
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]int64
		used       int
		pending    int
		nextTag    byte
		hasTag     bool
	)

	for index := uint32(0); index < count; index++ {
		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		var (
			keyTag        byte
			valTag        byte
			outlierKey    string
			hasOutlierKey bool
			keyLen        uint64
		)

		if hasTag {
			keyTag = nextTag
			hasTag = false
		} else {
			if err = r.readStreamBytes("decode string", s.scratch[:1], false); err != nil {
				return err
			}

			keyTag = s.scratch[0]
		}

		if keyTag >= 0xa0 && keyTag <= 0xbf {
			keyLen = uint64(keyTag & 0x1f)
			if keyLen > maxPayload {
				return r.fail(ErrLimitExceeded)
			}
		} else if keyLen, err = r.readStringHeaderGeneric(keyTag, maxPayload); err != nil {
			return err
		}

		if keyLen > stringSlabMaxItem {
			var buf = make([]byte, int(keyLen))
			if err = r.readStreamBytes("decode string", buf, true); err != nil {
				return err
			}

			outlierKey = string(buf)
			hasOutlierKey = true
			if err = r.readStreamBytes("decode int64", s.scratch[:1], false); err != nil {
				return err
			}

			valTag = s.scratch[0]
		} else {
			var keySize = int(keyLen)
			if used+keySize+1 > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if valTag, err = r.readStreamBytesWithNextTag("decode string", slabBuf[used:used+keySize+1], keySize); err != nil {
				return err
			}

			used += keySize
		}

		var (
			value int64
			extra int
		)

		if index+1 < count {
			extra = 1
		}

		if valTag <= 0x7f {
			value = int64(valTag)
		} else if valTag >= 0xe0 {
			value = int64(int8(valTag))
		} else if value, nextTag, hasTag, err = r.readCoalescedInt64(valTag, extra); err != nil {
			return err
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = value
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	return nil
}

func (r *Reader) decodeMapStringInt64Buffer(bb *bytes.Buffer, dst map[string]int64, count uint32) (err error) {
	var (
		raw        = bb.Bytes()
		pos        int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]int64
		used       int
		pending    int
	)

	for index := uint32(0); index < count; index++ {
		var (
			keySpan []byte
			value   int64
			step    int
			ok      bool
			valueOK bool
		)

		if keySpan, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, step, ok = decodeStr8BytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, pos, err = r.readStringSpanFromBuffer(bb, raw, pos, maxPayload); err != nil {
			return err
		}

		if pos < len(raw) {
			var tag = raw[pos]
			if tag <= 0x7f {
				value = int64(tag)
				pos++
				valueOK = true
			} else if tag >= 0xe0 {
				value = int64(int8(tag))
				pos++
				valueOK = true
			} else {
				switch tag {
				case 0xcc:
					if len(raw)-pos >= 2 {
						value = int64(raw[pos+1])
						pos += 2
						valueOK = true
					}
				case 0xcd:
					if len(raw)-pos >= 3 {
						value = int64(binary.BigEndian.Uint16(raw[pos+1 : pos+3]))
						pos += 3
						valueOK = true
					}
				case 0xce:
					if len(raw)-pos >= 5 {
						value = int64(binary.BigEndian.Uint32(raw[pos+1 : pos+5]))
						pos += 5
						valueOK = true
					}
				case 0xd0:
					if len(raw)-pos >= 2 {
						value = int64(int8(raw[pos+1]))
						pos += 2
						valueOK = true
					}
				case 0xd1:
					if len(raw)-pos >= 3 {
						value = int64(int16(binary.BigEndian.Uint16(raw[pos+1 : pos+3])))
						pos += 3
						valueOK = true
					}
				case 0xd2:
					if len(raw)-pos >= 5 {
						value = int64(int32(binary.BigEndian.Uint32(raw[pos+1 : pos+5])))
						pos += 5
						valueOK = true
					}
				case 0xd3:
					if len(raw)-pos >= 9 {
						value = int64(binary.BigEndian.Uint64(raw[pos+1 : pos+9]))
						pos += 9
						valueOK = true
					}
				}
			}
		}

		if !valueOK {
			if value, pos, err = r.decodeInt64FromBuffer(bb, raw, pos); err != nil {
				return err
			}
		}

		var keySize = len(keySpan)
		if keySize > stringSlabMaxItem {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[string(keySpan)] = value
			continue
		}

		if pending == len(keyEnds) || used+keySize > len(slabBuf) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySize > 0 {
			copy(slabBuf[used:], keySpan)
			used += keySize
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	_ = bb.Next(pos)
	return nil
}

func (r *Reader) decodeMapStringInt64Reader(br *bytes.Reader, dst map[string]int64, count uint32) (err error) {
	var (
		buf        [256]byte
		pos        int
		n          int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]int64
		used       int
		pending    int
		hasMore    bool
	)

	n, _ = br.Read(buf[:])
	hasMore = br.Len() > 0
	for index := uint32(0); index < count; index++ {
		if hasMore && n-pos < 48 {
			pos, n = refillReaderBuf(br, &buf, pos, n)
			hasMore = br.Len() > 0
		}

		var (
			keySpan       []byte
			outlierKey    string
			hasOutlierKey bool
			value         int64
			step          int
			ok            bool
			valueOK       bool
		)

		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySpan, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var keySize = len(keySpan)
			if used+keySize > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if keySize > 0 {
				copy(slabBuf[used:], keySpan)
				used += keySize
			}
		} else {
			var keyLen uint64
			if keyLen, pos, n, err = r.readStringHeaderFromReaderBuf(br, &buf, pos, n, maxPayload); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			if keyLen > stringSlabMaxItem {
				if outlierKey, pos, n, err = r.readStringBodyAllocFromReaderBuf(br, &buf, pos, n, keyLen); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				hasOutlierKey = true
			} else if keyLen > 0 {
				var keySize = int(keyLen)
				if used+keySize > len(slabBuf) {
					flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
					used = 0
					pending = 0
				}

				if pos, n, err = r.readStringBytesFromReaderBuf(br, &buf, pos, n, slabBuf[used:used+keySize]); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				used += keySize
			}
		}

		if pos < n {
			var tag = buf[pos]
			if tag <= 0x7f {
				value = int64(tag)
				pos++
				valueOK = true
			} else if tag >= 0xe0 {
				value = int64(int8(tag))
				pos++
				valueOK = true
			} else {
				switch tag {
				case 0xcc:
					if n-pos >= 2 {
						value = int64(buf[pos+1])
						pos += 2
						valueOK = true
					}
				case 0xcd:
					if n-pos >= 3 {
						value = int64(binary.BigEndian.Uint16(buf[pos+1 : pos+3]))
						pos += 3
						valueOK = true
					}
				case 0xce:
					if n-pos >= 5 {
						value = int64(binary.BigEndian.Uint32(buf[pos+1 : pos+5]))
						pos += 5
						valueOK = true
					}
				case 0xd0:
					if n-pos >= 2 {
						value = int64(int8(buf[pos+1]))
						pos += 2
						valueOK = true
					}
				case 0xd1:
					if n-pos >= 3 {
						value = int64(int16(binary.BigEndian.Uint16(buf[pos+1 : pos+3])))
						pos += 3
						valueOK = true
					}
				case 0xd2:
					if n-pos >= 5 {
						value = int64(int32(binary.BigEndian.Uint32(buf[pos+1 : pos+5])))
						pos += 5
						valueOK = true
					}
				case 0xd3:
					if n-pos >= 9 {
						value = int64(binary.BigEndian.Uint64(buf[pos+1 : pos+9]))
						pos += 9
						valueOK = true
					}
				}
			}
		}

		if !valueOK {
			if value, pos, n, err = r.decodeInt64FromReaderBuf(br, &buf, pos, n); err != nil {
				return err
			}

			hasMore = br.Len() > 0
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = value
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	rewindReaderBuf(br, pos, n)
	return nil
}

func (r *Reader) decodeMapStringUint64(dst map[string]uint64, count uint32) (handled bool, err error) {
	if count <= 1 {
		return false, nil
	}

	var (
		bb *bytes.Buffer
		br *bytes.Reader
		ok bool
	)

	if bb, br, ok = r.batchSource(); !ok {
		if r.canBatchGeneric() {
			return true, r.decodeMapStringUint64Generic(dst, count)
		}

		return false, nil
	}

	if bb != nil {
		return true, r.decodeMapStringUint64Buffer(bb, dst, count)
	}

	return true, r.decodeMapStringUint64Reader(br, dst, count)
}

func (r *Reader) decodeMapStringUint64Generic(dst map[string]uint64, count uint32) (err error) {
	var (
		s          = r.state
		maxPayload = s.limits.MaxPayloadBytes
		slabBuf    = r.payloadBuffer(stringMapSlabSize)
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]uint64
		used       int
		pending    int
		nextTag    byte
		hasTag     bool
	)

	for index := uint32(0); index < count; index++ {
		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		var (
			keyTag        byte
			valTag        byte
			outlierKey    string
			hasOutlierKey bool
			keyLen        uint64
		)

		if hasTag {
			keyTag = nextTag
			hasTag = false
		} else {
			if err = r.readStreamBytes("decode string", s.scratch[:1], false); err != nil {
				return err
			}

			keyTag = s.scratch[0]
		}

		if keyTag >= 0xa0 && keyTag <= 0xbf {
			keyLen = uint64(keyTag & 0x1f)
			if keyLen > maxPayload {
				return r.fail(ErrLimitExceeded)
			}
		} else if keyLen, err = r.readStringHeaderGeneric(keyTag, maxPayload); err != nil {
			return err
		}

		if keyLen > stringSlabMaxItem {
			var buf = make([]byte, int(keyLen))
			if err = r.readStreamBytes("decode string", buf, true); err != nil {
				return err
			}

			outlierKey = string(buf)
			hasOutlierKey = true
			if err = r.readStreamBytes("decode uint64", s.scratch[:1], false); err != nil {
				return err
			}

			valTag = s.scratch[0]
		} else {
			var keySize = int(keyLen)
			if used+keySize+1 > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if valTag, err = r.readStreamBytesWithNextTag("decode string", slabBuf[used:used+keySize+1], keySize); err != nil {
				return err
			}

			used += keySize
		}

		var (
			value uint64
			extra int
		)

		if index+1 < count {
			extra = 1
		}

		if valTag <= 0x7f {
			value = uint64(valTag)
		} else if valTag >= 0xe0 {
			return r.fail(ErrOverflow)
		} else if value, nextTag, hasTag, err = r.readCoalescedUint64(valTag, extra); err != nil {
			return err
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = value
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	return nil
}

func (r *Reader) decodeMapStringUint64Buffer(bb *bytes.Buffer, dst map[string]uint64, count uint32) (err error) {
	var (
		raw        = bb.Bytes()
		pos        int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]uint64
		used       int
		pending    int
	)

	for index := uint32(0); index < count; index++ {
		var (
			keySpan []byte
			value   uint64
			step    int
			ok      bool
			valueOK bool
		)

		if keySpan, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, step, ok = decodeStr8BytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, pos, err = r.readStringSpanFromBuffer(bb, raw, pos, maxPayload); err != nil {
			return err
		}

		if pos < len(raw) {
			var tag = raw[pos]
			if tag <= 0x7f {
				value = uint64(tag)
				pos++
				valueOK = true
			} else {
				switch tag {
				case 0xcc:
					if len(raw)-pos >= 2 {
						value = uint64(raw[pos+1])
						pos += 2
						valueOK = true
					}
				case 0xcd:
					if len(raw)-pos >= 3 {
						value = uint64(binary.BigEndian.Uint16(raw[pos+1 : pos+3]))
						pos += 3
						valueOK = true
					}
				case 0xce:
					if len(raw)-pos >= 5 {
						value = uint64(binary.BigEndian.Uint32(raw[pos+1 : pos+5]))
						pos += 5
						valueOK = true
					}
				case 0xcf:
					if len(raw)-pos >= 9 {
						value = binary.BigEndian.Uint64(raw[pos+1 : pos+9])
						pos += 9
						valueOK = true
					}
				}
			}
		}

		if !valueOK {
			if value, pos, err = r.decodeUint64FromBuffer(bb, raw, pos); err != nil {
				return err
			}
		}

		var keySize = len(keySpan)
		if keySize > stringSlabMaxItem {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[string(keySpan)] = value
			continue
		}

		if pending == len(keyEnds) || used+keySize > len(slabBuf) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySize > 0 {
			copy(slabBuf[used:], keySpan)
			used += keySize
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	_ = bb.Next(pos)
	return nil
}

func (r *Reader) decodeMapStringUint64Reader(br *bytes.Reader, dst map[string]uint64, count uint32) (err error) {
	var (
		buf        [256]byte
		pos        int
		n          int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]uint64
		used       int
		pending    int
		hasMore    bool
	)

	n, _ = br.Read(buf[:])
	hasMore = br.Len() > 0
	for index := uint32(0); index < count; index++ {
		if hasMore && n-pos < 48 {
			pos, n = refillReaderBuf(br, &buf, pos, n)
			hasMore = br.Len() > 0
		}

		var (
			keySpan       []byte
			outlierKey    string
			hasOutlierKey bool
			value         uint64
			step          int
			ok            bool
			valueOK       bool
		)

		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySpan, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var keySize = len(keySpan)
			if used+keySize > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if keySize > 0 {
				copy(slabBuf[used:], keySpan)
				used += keySize
			}
		} else {
			var keyLen uint64
			if keyLen, pos, n, err = r.readStringHeaderFromReaderBuf(br, &buf, pos, n, maxPayload); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			if keyLen > stringSlabMaxItem {
				if outlierKey, pos, n, err = r.readStringBodyAllocFromReaderBuf(br, &buf, pos, n, keyLen); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				hasOutlierKey = true
			} else if keyLen > 0 {
				var keySize = int(keyLen)
				if used+keySize > len(slabBuf) {
					flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
					used = 0
					pending = 0
				}

				if pos, n, err = r.readStringBytesFromReaderBuf(br, &buf, pos, n, slabBuf[used:used+keySize]); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				used += keySize
			}
		}

		if pos < n {
			var tag = buf[pos]
			if tag <= 0x7f {
				value = uint64(tag)
				pos++
				valueOK = true
			} else {
				switch tag {
				case 0xcc:
					if n-pos >= 2 {
						value = uint64(buf[pos+1])
						pos += 2
						valueOK = true
					}
				case 0xcd:
					if n-pos >= 3 {
						value = uint64(binary.BigEndian.Uint16(buf[pos+1 : pos+3]))
						pos += 3
						valueOK = true
					}
				case 0xce:
					if n-pos >= 5 {
						value = uint64(binary.BigEndian.Uint32(buf[pos+1 : pos+5]))
						pos += 5
						valueOK = true
					}
				case 0xcf:
					if n-pos >= 9 {
						value = binary.BigEndian.Uint64(buf[pos+1 : pos+9])
						pos += 9
						valueOK = true
					}
				}
			}
		}

		if !valueOK {
			if value, pos, n, err = r.decodeUint64FromReaderBuf(br, &buf, pos, n); err != nil {
				return err
			}

			hasMore = br.Len() > 0
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = value
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	rewindReaderBuf(br, pos, n)
	return nil
}

func (r *Reader) decodeMapStringFloat64(dst map[string]float64, count uint32) (handled bool, err error) {
	if count <= 1 {
		return false, nil
	}

	var (
		bb *bytes.Buffer
		br *bytes.Reader
		ok bool
	)

	if bb, br, ok = r.batchSource(); !ok {
		if r.canBatchGeneric() {
			return true, r.decodeMapStringFloat64Generic(dst, count)
		}

		return false, nil
	}

	if bb != nil {
		return true, r.decodeMapStringFloat64Buffer(bb, dst, count)
	}

	return true, r.decodeMapStringFloat64Reader(br, dst, count)
}

func (r *Reader) decodeMapStringFloat64Generic(dst map[string]float64, count uint32) (err error) {
	var (
		s          = r.state
		maxPayload = s.limits.MaxPayloadBytes
		slabBuf    = r.payloadBuffer(stringMapSlabSize)
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]float64
		used       int
		pending    int
		nextTag    byte
		hasTag     bool
	)

	for index := uint32(0); index < count; index++ {
		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		var (
			keyTag        byte
			valTag        byte
			outlierKey    string
			hasOutlierKey bool
			keyLen        uint64
		)

		if hasTag {
			keyTag = nextTag
			hasTag = false
		} else {
			if err = r.readStreamBytes("decode string", s.scratch[:1], false); err != nil {
				return err
			}

			keyTag = s.scratch[0]
		}

		if keyTag >= 0xa0 && keyTag <= 0xbf {
			keyLen = uint64(keyTag & 0x1f)
			if keyLen > maxPayload {
				return r.fail(ErrLimitExceeded)
			}
		} else if keyLen, err = r.readStringHeaderGeneric(keyTag, maxPayload); err != nil {
			return err
		}

		if keyLen > stringSlabMaxItem {
			var buf = make([]byte, int(keyLen))
			if err = r.readStreamBytes("decode string", buf, true); err != nil {
				return err
			}

			outlierKey = string(buf)
			hasOutlierKey = true
			if err = r.readStreamBytes("decode float64", s.scratch[:1], false); err != nil {
				return err
			}

			valTag = s.scratch[0]
		} else {
			var keySize = int(keyLen)
			if used+keySize+1 > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if valTag, err = r.readStreamBytesWithNextTag("decode string", slabBuf[used:used+keySize+1], keySize); err != nil {
				return err
			}

			used += keySize
		}

		var (
			value float64
			extra int
		)

		if index+1 < count {
			extra = 1
		}

		switch valTag {
		case 0xcb:
			if extra == 1 {
				if nextTag, err = r.readStreamBytesWithNextTag("decode float64", s.scratch[:9], 8); err != nil {
					return err
				}

				hasTag = true
			} else if err = r.readStreamBytes("decode float64", s.scratch[:8], true); err != nil {
				return err
			}

			value = math.Float64frombits(binary.BigEndian.Uint64(s.scratch[:8]))
		case 0xca:
			if extra == 1 {
				if nextTag, err = r.readStreamBytesWithNextTag("decode float64", s.scratch[:5], 4); err != nil {
					return err
				}

				hasTag = true
			} else if err = r.readStreamBytes("decode float64", s.scratch[:4], true); err != nil {
				return err
			}

			value = float64(math.Float32frombits(binary.BigEndian.Uint32(s.scratch[:4])))
		default:
			s.tag = valTag
			s.hasTag = true
			if value, err = r.DecodeFloat64(); err != nil {
				return err
			}
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = value
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	return nil
}

func (r *Reader) decodeMapStringFloat64Buffer(bb *bytes.Buffer, dst map[string]float64, count uint32) (err error) {
	var (
		raw        = bb.Bytes()
		pos        int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]float64
		used       int
		pending    int
	)

	for index := uint32(0); index < count; index++ {
		var (
			keySpan []byte
			value   float64
			step    int
			ok      bool
		)

		if keySpan, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, step, ok = decodeStr8BytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, pos, err = r.readStringSpanFromBuffer(bb, raw, pos, maxPayload); err != nil {
			return err
		}

		if len(raw)-pos >= 9 && raw[pos] == 0xcb {
			value = math.Float64frombits(binary.BigEndian.Uint64(raw[pos+1 : pos+9]))
			pos += 9
		} else if value, pos, err = r.decodeFloat64FromBuffer(bb, raw, pos); err != nil {
			return err
		}

		var keySize = len(keySpan)
		if keySize > stringSlabMaxItem {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[string(keySpan)] = value
			continue
		}

		if pending == len(keyEnds) || used+keySize > len(slabBuf) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySize > 0 {
			copy(slabBuf[used:], keySpan)
			used += keySize
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	_ = bb.Next(pos)
	return nil
}

func (r *Reader) decodeMapStringFloat64Reader(br *bytes.Reader, dst map[string]float64, count uint32) (err error) {
	var (
		buf        [256]byte
		pos        int
		n          int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]float64
		used       int
		pending    int
		hasMore    bool
	)

	n, _ = br.Read(buf[:])
	hasMore = br.Len() > 0
	for index := uint32(0); index < count; index++ {
		if hasMore && n-pos < 48 {
			pos, n = refillReaderBuf(br, &buf, pos, n)
			hasMore = br.Len() > 0
		}

		var (
			keySpan       []byte
			outlierKey    string
			hasOutlierKey bool
			value         float64
			step          int
			ok            bool
		)

		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySpan, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var keySize = len(keySpan)
			if used+keySize > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if keySize > 0 {
				copy(slabBuf[used:], keySpan)
				used += keySize
			}
		} else {
			var keyLen uint64
			if keyLen, pos, n, err = r.readStringHeaderFromReaderBuf(br, &buf, pos, n, maxPayload); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			if keyLen > stringSlabMaxItem {
				if outlierKey, pos, n, err = r.readStringBodyAllocFromReaderBuf(br, &buf, pos, n, keyLen); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				hasOutlierKey = true
			} else if keyLen > 0 {
				var keySize = int(keyLen)
				if used+keySize > len(slabBuf) {
					flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
					used = 0
					pending = 0
				}

				if pos, n, err = r.readStringBytesFromReaderBuf(br, &buf, pos, n, slabBuf[used:used+keySize]); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				used += keySize
			}
		}

		if n-pos >= 9 && buf[pos] == 0xcb {
			value = math.Float64frombits(binary.BigEndian.Uint64(buf[pos+1 : pos+9]))
			pos += 9
		} else {
			if value, pos, n, err = r.decodeFloat64FromReaderBuf(br, &buf, pos, n); err != nil {
				return err
			}

			hasMore = br.Len() > 0
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = value
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	rewindReaderBuf(br, pos, n)
	return nil
}

func (r *Reader) decodeMapStringBool(dst map[string]bool, count uint32) (handled bool, err error) {
	if count <= 1 {
		return false, nil
	}

	var (
		bb *bytes.Buffer
		br *bytes.Reader
		ok bool
	)

	if bb, br, ok = r.batchSource(); !ok {
		if r.canBatchGeneric() {
			return true, r.decodeMapStringBoolGeneric(dst, count)
		}

		return false, nil
	}

	if bb != nil {
		return true, r.decodeMapStringBoolBuffer(bb, dst, count)
	}

	return true, r.decodeMapStringBoolReader(br, dst, count)
}

func (r *Reader) decodeMapStringBoolGeneric(dst map[string]bool, count uint32) (err error) {
	var (
		s          = r.state
		maxPayload = s.limits.MaxPayloadBytes
		slabBuf    = r.payloadBuffer(stringMapSlabSize)
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]bool
		used       int
		pending    int
	)

	for index := uint32(0); index < count; index++ {
		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		var (
			keyTag        byte
			valTag        byte
			outlierKey    string
			hasOutlierKey bool
			keyLen        uint64
		)

		if err = r.readStreamBytes("decode string", s.scratch[:1], false); err != nil {
			return err
		}

		keyTag = s.scratch[0]
		if keyTag >= 0xa0 && keyTag <= 0xbf {
			keyLen = uint64(keyTag & 0x1f)
			if keyLen > maxPayload {
				return r.fail(ErrLimitExceeded)
			}
		} else if keyLen, err = r.readStringHeaderGeneric(keyTag, maxPayload); err != nil {
			return err
		}

		if keyLen > stringSlabMaxItem {
			var buf = make([]byte, int(keyLen))
			if err = r.readStreamBytes("decode string", buf, true); err != nil {
				return err
			}

			outlierKey = string(buf)
			hasOutlierKey = true
			if err = r.readStreamBytes("decode bool", s.scratch[:1], false); err != nil {
				return err
			}

			valTag = s.scratch[0]
		} else {
			var keySize = int(keyLen)
			if used+keySize+1 > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if valTag, err = r.readStreamBytesWithNextTag("decode string", slabBuf[used:used+keySize+1], keySize); err != nil {
				return err
			}

			used += keySize
		}

		var value bool
		if valTag == 0xc2 || valTag == 0xc3 {
			value = valTag == 0xc3
		} else {
			s.tag = valTag
			s.hasTag = true
			if value, err = r.DecodeBool(); err != nil {
				return err
			}
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = value
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	return nil
}

func (r *Reader) decodeMapStringBoolBuffer(bb *bytes.Buffer, dst map[string]bool, count uint32) (err error) {
	var (
		raw        = bb.Bytes()
		pos        int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]bool
		used       int
		pending    int
	)

	for index := uint32(0); index < count; index++ {
		var (
			keySpan []byte
			value   bool
			step    int
			ok      bool
		)

		if keySpan, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, step, ok = decodeStr8BytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, pos, err = r.readStringSpanFromBuffer(bb, raw, pos, maxPayload); err != nil {
			return err
		}

		if pos < len(raw) && (raw[pos] == 0xc2 || raw[pos] == 0xc3) {
			value = raw[pos] == 0xc3
			pos++
		} else if value, pos, err = r.decodeBoolFromBuffer(bb, raw, pos); err != nil {
			return err
		}

		var keySize = len(keySpan)
		if keySize > stringSlabMaxItem {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[string(keySpan)] = value
			continue
		}

		if pending == len(keyEnds) || used+keySize > len(slabBuf) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySize > 0 {
			copy(slabBuf[used:], keySpan)
			used += keySize
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	_ = bb.Next(pos)
	return nil
}

func (r *Reader) decodeMapStringBoolReader(br *bytes.Reader, dst map[string]bool, count uint32) (err error) {
	var (
		buf        [256]byte
		pos        int
		n          int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		values     [stringMapSlabBatch]bool
		used       int
		pending    int
		hasMore    bool
	)

	n, _ = br.Read(buf[:])
	hasMore = br.Len() > 0
	for index := uint32(0); index < count; index++ {
		if hasMore && n-pos < 48 {
			pos, n = refillReaderBuf(br, &buf, pos, n)
			hasMore = br.Len() > 0
		}

		var (
			keySpan       []byte
			outlierKey    string
			hasOutlierKey bool
			value         bool
			step          int
			ok            bool
		)

		if pending == len(keyEnds) {
			flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
			used = 0
			pending = 0
		}

		if keySpan, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var keySize = len(keySpan)
			if used+keySize > len(slabBuf) {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			if keySize > 0 {
				copy(slabBuf[used:], keySpan)
				used += keySize
			}
		} else {
			var keyLen uint64
			if keyLen, pos, n, err = r.readStringHeaderFromReaderBuf(br, &buf, pos, n, maxPayload); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			if keyLen > stringSlabMaxItem {
				if outlierKey, pos, n, err = r.readStringBodyAllocFromReaderBuf(br, &buf, pos, n, keyLen); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				hasOutlierKey = true
			} else if keyLen > 0 {
				var keySize = int(keyLen)
				if used+keySize > len(slabBuf) {
					flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
					used = 0
					pending = 0
				}

				if pos, n, err = r.readStringBytesFromReaderBuf(br, &buf, pos, n, slabBuf[used:used+keySize]); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				used += keySize
			}
		}

		if pos < n && (buf[pos] == 0xc2 || buf[pos] == 0xc3) {
			value = buf[pos] == 0xc3
			pos++
		} else {
			if value, pos, n, err = r.decodeBoolFromReaderBuf(br, &buf, pos, n); err != nil {
				return err
			}

			hasMore = br.Len() > 0
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = value
			continue
		}

		keyEnds[pending] = uint16(used)
		values[pending] = value
		pending++
	}
	if pending > 0 {
		flushStringMapSlab(dst, slabBuf[:used], keyEnds[:pending], values[:pending], pending)
	}

	rewindReaderBuf(br, pos, n)
	return nil
}

func (r *Reader) decodeMapStringString(dst map[string]string, count uint32) (handled bool, err error) {
	if count <= 1 {
		return false, nil
	}

	var (
		bb *bytes.Buffer
		br *bytes.Reader
		ok bool
	)

	if bb, br, ok = r.batchSource(); !ok {
		if r.canBatchGeneric() {
			return true, r.decodeMapStringStringGeneric(dst, count)
		}

		return false, nil
	}

	if bb != nil {
		return true, r.decodeMapStringStringBuffer(bb, dst, count)
	}

	return true, r.decodeMapStringStringReader(br, dst, count)
}

func (r *Reader) decodeMapStringStringGeneric(dst map[string]string, count uint32) (err error) {
	var (
		s          = r.state
		maxPayload = s.limits.MaxPayloadBytes
		slabBuf    = r.payloadBuffer(stringMapSlabSize)
		keyEnds    [stringMapSlabBatch]uint16
		valEnds    [stringMapSlabBatch]uint16
		used       int
		pending    int
		nextTag    byte
		hasTag     bool
	)

	for index := uint32(0); index < count; index++ {
		if pending == len(keyEnds) {
			flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
			used = 0
			pending = 0
		}

		var (
			keyTag        byte
			valTag        byte
			outlierKey    string
			hasOutlierKey bool
			keyStart      int
			keyEnd        int
			keyLen        uint64
		)

		if hasTag {
			keyTag = nextTag
			hasTag = false
		} else {
			if err = r.readStreamBytes("decode string", s.scratch[:1], false); err != nil {
				return err
			}

			keyTag = s.scratch[0]
		}

		if keyTag >= 0xa0 && keyTag <= 0xbf {
			keyLen = uint64(keyTag & 0x1f)
			if keyLen > maxPayload {
				return r.fail(ErrLimitExceeded)
			}
		} else if keyLen, err = r.readStringHeaderGeneric(keyTag, maxPayload); err != nil {
			return err
		}

		if keyLen > stringSlabMaxItem {
			var buf = make([]byte, int(keyLen))
			if err = r.readStreamBytes("decode string", buf, true); err != nil {
				return err
			}

			outlierKey = string(buf)
			hasOutlierKey = true
		} else {
			var keySize = int(keyLen)
			if used+keySize+1 > len(slabBuf) {
				flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
				used = 0
				pending = 0
			}

			keyStart = used
			if valTag, err = r.readStreamBytesWithNextTag("decode string", slabBuf[used:used+keySize+1], keySize); err != nil {
				return err
			}

			used += keySize
			keyEnd = used
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
				used = 0
				pending = 0
			}

			var val string
			if val, err = r.DecodeString(); err != nil {
				return err
			}

			dst[outlierKey] = val
			continue
		}

		var valLen uint64
		if valTag >= 0xa0 && valTag <= 0xbf {
			valLen = uint64(valTag & 0x1f)
			if valLen > maxPayload {
				return r.fail(ErrLimitExceeded)
			}
		} else if valLen, err = r.readStringHeaderGeneric(valTag, maxPayload); err != nil {
			return err
		}

		if valLen == 0 {
			keyEnds[pending] = uint16(keyEnd)
			valEnds[pending] = uint16(used)
			pending++
			continue
		}

		if valLen > stringSlabMaxItem {
			var valBuf = make([]byte, int(valLen))
			if err = r.readStreamBytes("decode string", valBuf, true); err != nil {
				return err
			}

			var key = flushStringMapStringSlabWithKey(dst, slabBuf[:keyEnd], keyEnds[:pending], valEnds[:pending], pending, keyStart)
			used = 0
			pending = 0
			dst[key] = string(valBuf)
			continue
		}

		var (
			valSize = int(valLen)
			extra   int
		)

		if index+1 < count {
			extra = 1
		}

		if used+valSize+extra > len(slabBuf) {
			flushStringMapStringSlab(dst, slabBuf[:keyStart], keyEnds[:pending], valEnds[:pending], pending)
			var keySize = keyEnd - keyStart
			if keySize > 0 {
				copy(slabBuf[:keySize], slabBuf[keyStart:keyEnd])
			}

			keyStart = 0
			keyEnd = keySize
			used = keySize
			pending = 0
			if used+valSize+extra > len(slabBuf) {
				extra = 0
			}
		}

		if extra == 1 {
			if nextTag, err = r.readStreamBytesWithNextTag("decode string", slabBuf[used:used+valSize+1], valSize); err != nil {
				return err
			}

			hasTag = true
		} else if err = r.readStreamBytes("decode string", slabBuf[used:used+valSize], true); err != nil {
			return err
		}

		used += valSize

		keyEnds[pending] = uint16(keyEnd)
		valEnds[pending] = uint16(used)
		pending++
	}
	if pending > 0 {
		flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
	}

	return nil
}

func (r *Reader) decodeMapStringStringBuffer(bb *bytes.Buffer, dst map[string]string, count uint32) (err error) {
	var (
		raw        = bb.Bytes()
		pos        int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		valEnds    [stringMapSlabBatch]uint16
		used       int
		pending    int
	)

	for index := uint32(0); index < count; index++ {
		var (
			keySpan []byte
			valSpan []byte
			step    int
			ok      bool
		)

		if keySpan, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, step, ok = decodeStr8BytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, pos, err = r.readStringSpanFromBuffer(bb, raw, pos, maxPayload); err != nil {
			return err
		}

		if valSpan, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if valSpan, step, ok = decodeStr8BytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if valSpan, pos, err = r.readStringSpanFromBuffer(bb, raw, pos, maxPayload); err != nil {
			return err
		}

		var (
			keySize = len(keySpan)
			valSize = len(valSpan)
		)

		if keySize > stringSlabMaxItem || valSize > stringSlabMaxItem {
			if pending > 0 {
				flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
				used = 0
				pending = 0
			}

			var (
				key string
				val string
			)

			if keySize > 0 {
				key = string(keySpan)
			}

			if valSize > 0 {
				val = string(valSpan)
			}

			dst[key] = val
			continue
		}

		if pending == len(keyEnds) || used+keySize+valSize > len(slabBuf) {
			flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
			used = 0
			pending = 0
		}

		if keySize > 0 {
			copy(slabBuf[used:], keySpan)
			used += keySize
		}

		keyEnds[pending] = uint16(used)
		if valSize > 0 {
			copy(slabBuf[used:], valSpan)
			used += valSize
		}

		valEnds[pending] = uint16(used)
		pending++
	}
	if pending > 0 {
		flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
	}

	_ = bb.Next(pos)
	return nil
}

func (r *Reader) decodeMapStringStringReader(br *bytes.Reader, dst map[string]string, count uint32) (err error) {
	var (
		buf        [256]byte
		pos        int
		n          int
		maxPayload = r.state.limits.MaxPayloadBytes
		slabBuf    [stringMapSlabSize]byte
		keyEnds    [stringMapSlabBatch]uint16
		valEnds    [stringMapSlabBatch]uint16
		used       int
		pending    int
		hasMore    bool
	)

	n, _ = br.Read(buf[:])
	hasMore = br.Len() > 0
	for index := uint32(0); index < count; index++ {
		if hasMore && n-pos < 64 {
			pos, n = refillReaderBuf(br, &buf, pos, n)
			hasMore = br.Len() > 0
		}

		if pending == len(keyEnds) {
			flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
			used = 0
			pending = 0
		}

		var (
			keySpan       []byte
			valSpan       []byte
			outlierKey    string
			hasOutlierKey bool
			keyStart      int
			keyEnd        int
			step          int
			ok            bool
		)

		if keySpan, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var keySize = len(keySpan)
			if used+keySize > len(slabBuf) {
				flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
				used = 0
				pending = 0
			}

			keyStart = used
			if keySize > 0 {
				copy(slabBuf[used:], keySpan)
				used += keySize
			}

			keyEnd = used
		} else {
			var keyLen uint64
			if keyLen, pos, n, err = r.readStringHeaderFromReaderBuf(br, &buf, pos, n, maxPayload); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			if keyLen > stringSlabMaxItem {
				if outlierKey, pos, n, err = r.readStringBodyAllocFromReaderBuf(br, &buf, pos, n, keyLen); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				hasOutlierKey = true
			} else {
				var keySize = int(keyLen)
				if used+keySize > len(slabBuf) {
					flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
					used = 0
					pending = 0
				}

				keyStart = used
				if keySize > 0 {
					if pos, n, err = r.readStringBytesFromReaderBuf(br, &buf, pos, n, slabBuf[used:used+keySize]); err != nil {
						return err
					}

					hasMore = br.Len() > 0
					used += keySize
				}

				keyEnd = used
			}
		}

		if hasOutlierKey {
			var val string
			if val, pos, n, err = r.decodeStringFromReaderBuf(br, &buf, pos, n, maxPayload); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			if pending > 0 {
				flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
				used = 0
				pending = 0
			}

			dst[outlierKey] = val
			continue
		}

		if hasMore && n-pos < 32 {
			pos, n = refillReaderBuf(br, &buf, pos, n)
			hasMore = br.Len() > 0
		}

		if valSpan, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var valSize = len(valSpan)
			if used+valSize > len(slabBuf) {
				flushStringMapStringSlab(dst, slabBuf[:keyStart], keyEnds[:pending], valEnds[:pending], pending)
				var keySize = keyEnd - keyStart
				if keySize > 0 {
					copy(slabBuf[:keySize], slabBuf[keyStart:keyEnd])
				}

				keyStart = 0
				keyEnd = keySize
				used = keySize
				pending = 0
			}

			if valSize > 0 {
				copy(slabBuf[used:], valSpan)
				used += valSize
			}

			keyEnds[pending] = uint16(keyEnd)
			valEnds[pending] = uint16(used)
			pending++
			continue
		}

		var valLen uint64
		if valLen, pos, n, err = r.readStringHeaderFromReaderBuf(br, &buf, pos, n, maxPayload); err != nil {
			return err
		}

		hasMore = br.Len() > 0
		if valLen > stringSlabMaxItem {
			var outlierVal string
			if outlierVal, pos, n, err = r.readStringBodyAllocFromReaderBuf(br, &buf, pos, n, valLen); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			var key = flushStringMapStringSlabWithKey(dst, slabBuf[:keyEnd], keyEnds[:pending], valEnds[:pending], pending, keyStart)
			used = 0
			pending = 0
			dst[key] = outlierVal
			continue
		}

		var valSize = int(valLen)
		if used+valSize > len(slabBuf) {
			flushStringMapStringSlab(dst, slabBuf[:keyStart], keyEnds[:pending], valEnds[:pending], pending)
			var keySize = keyEnd - keyStart
			if keySize > 0 {
				copy(slabBuf[:keySize], slabBuf[keyStart:keyEnd])
			}

			keyStart = 0
			keyEnd = keySize
			used = keySize
			pending = 0
		}

		if valSize > 0 {
			if pos, n, err = r.readStringBytesFromReaderBuf(br, &buf, pos, n, slabBuf[used:used+valSize]); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			used += valSize
		}

		keyEnds[pending] = uint16(keyEnd)
		valEnds[pending] = uint16(used)
		pending++
	}
	if pending > 0 {
		flushStringMapStringSlab(dst, slabBuf[:used], keyEnds[:pending], valEnds[:pending], pending)
	}

	rewindReaderBuf(br, pos, n)
	return nil
}

func (r *Reader) decodeInt64FromBuffer(bb *bytes.Buffer, raw []byte, pos int) (value int64, nextPos int, err error) {
	if pos >= len(raw) {
		_ = bb.Next(pos)
		r.state.eof = true
		return 0, pos, r.fail(r.sourceError("decode int64", io.EOF))
	}

	var tag = raw[pos]
	pos++
	if tag <= 0x7f {
		return int64(tag), pos, nil
	}

	if tag >= 0xe0 {
		return int64(int8(tag)), pos, nil
	}

	var step int
	if value, step, err = decodeTaggedInt64Bytes(tag, raw[pos:]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			_ = bb.Next(len(raw))
			r.state.eof = true
			return 0, len(raw), r.fail(r.sourceError("decode int64", io.ErrUnexpectedEOF))
		}

		_ = bb.Next(pos + step)
		return 0, pos + step, r.fail(err)
	}

	return value, pos + step, nil
}

func (r *Reader) decodeInt64FromReaderBuf(br *bytes.Reader, buf *[256]byte, pos int, n int) (value int64, nextPos int, nextN int, err error) {
	if n-pos < 9 && br.Len() > 0 {
		pos, n = refillReaderBuf(br, buf, pos, n)
	}

	if pos >= n {
		r.state.eof = true
		return 0, pos, n, r.fail(r.sourceError("decode int64", io.EOF))
	}

	var tag = buf[pos]
	pos++
	if tag <= 0x7f {
		return int64(tag), pos, n, nil
	}

	if tag >= 0xe0 {
		return int64(int8(tag)), pos, n, nil
	}

	var step int
	if value, step, err = decodeTaggedInt64Bytes(tag, buf[pos:n]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			r.state.eof = true
			return 0, pos, n, r.fail(r.sourceError("decode int64", io.ErrUnexpectedEOF))
		}

		pos += step
		rewindReaderBuf(br, pos, n)
		return 0, pos, n, r.fail(err)
	}

	return value, pos + step, n, nil
}

func (r *Reader) decodeUint64FromBuffer(bb *bytes.Buffer, raw []byte, pos int) (value uint64, nextPos int, err error) {
	if pos >= len(raw) {
		_ = bb.Next(pos)
		r.state.eof = true
		return 0, pos, r.fail(r.sourceError("decode uint64", io.EOF))
	}

	var tag = raw[pos]
	pos++
	if tag <= 0x7f {
		return uint64(tag), pos, nil
	}

	if tag >= 0xe0 {
		_ = bb.Next(pos)
		return 0, pos, r.fail(ErrOverflow)
	}

	var step int
	if value, step, err = decodeTaggedUint64Bytes(tag, raw[pos:]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			_ = bb.Next(len(raw))
			r.state.eof = true
			return 0, len(raw), r.fail(r.sourceError("decode uint64", io.ErrUnexpectedEOF))
		}

		_ = bb.Next(pos + step)
		return 0, pos + step, r.fail(err)
	}

	return value, pos + step, nil
}

func (r *Reader) decodeUint64FromReaderBuf(br *bytes.Reader, buf *[256]byte, pos int, n int) (value uint64, nextPos int, nextN int, err error) {
	if n-pos < 9 && br.Len() > 0 {
		pos, n = refillReaderBuf(br, buf, pos, n)
	}

	if pos >= n {
		r.state.eof = true
		return 0, pos, n, r.fail(r.sourceError("decode uint64", io.EOF))
	}

	var tag = buf[pos]
	pos++
	if tag <= 0x7f {
		return uint64(tag), pos, n, nil
	}

	if tag >= 0xe0 {
		rewindReaderBuf(br, pos, n)
		return 0, pos, n, r.fail(ErrOverflow)
	}

	var step int
	if value, step, err = decodeTaggedUint64Bytes(tag, buf[pos:n]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			r.state.eof = true
			return 0, pos, n, r.fail(r.sourceError("decode uint64", io.ErrUnexpectedEOF))
		}

		pos += step
		rewindReaderBuf(br, pos, n)
		return 0, pos, n, r.fail(err)
	}

	return value, pos + step, n, nil
}

func (r *Reader) decodeFloat64FromBuffer(bb *bytes.Buffer, raw []byte, pos int) (value float64, nextPos int, err error) {
	if len(raw)-pos >= 9 && raw[pos] == 0xcb {
		return math.Float64frombits(binary.BigEndian.Uint64(raw[pos+1 : pos+9])), pos + 9, nil
	}

	if pos >= len(raw) {
		_ = bb.Next(pos)
		r.state.eof = true
		return 0, pos, r.fail(r.sourceError("decode float64", io.EOF))
	}

	var tag = raw[pos]
	pos++
	switch tag {
	case 0xcb:
		if len(raw)-pos < 8 {
			_ = bb.Next(len(raw))
			r.state.eof = true
			return 0, len(raw), r.fail(r.sourceError("decode float64", io.ErrUnexpectedEOF))
		}

		return math.Float64frombits(binary.BigEndian.Uint64(raw[pos : pos+8])), pos + 8, nil
	case 0xca:
		if len(raw)-pos < 4 {
			_ = bb.Next(len(raw))
			r.state.eof = true
			return 0, len(raw), r.fail(r.sourceError("decode float64", io.ErrUnexpectedEOF))
		}

		return float64(math.Float32frombits(binary.BigEndian.Uint32(raw[pos : pos+4]))), pos + 4, nil
	default:
		_ = bb.Next(pos)
		return 0, pos, r.fail(readTypeError(tag))
	}
}

func (r *Reader) decodeFloat64FromReaderBuf(br *bytes.Reader, buf *[256]byte, pos int, n int) (value float64, nextPos int, nextN int, err error) {
	if n-pos >= 9 && buf[pos] == 0xcb {
		return math.Float64frombits(binary.BigEndian.Uint64(buf[pos+1 : pos+9])), pos + 9, n, nil
	}

	if n-pos < 9 && br.Len() > 0 {
		pos, n = refillReaderBuf(br, buf, pos, n)
	}

	if pos >= n {
		r.state.eof = true
		return 0, pos, n, r.fail(r.sourceError("decode float64", io.EOF))
	}

	var tag = buf[pos]
	pos++
	switch tag {
	case 0xcb:
		if n-pos < 8 {
			r.state.eof = true
			return 0, pos, n, r.fail(r.sourceError("decode float64", io.ErrUnexpectedEOF))
		}

		return math.Float64frombits(binary.BigEndian.Uint64(buf[pos : pos+8])), pos + 8, n, nil
	case 0xca:
		if n-pos < 4 {
			r.state.eof = true
			return 0, pos, n, r.fail(r.sourceError("decode float64", io.ErrUnexpectedEOF))
		}

		return float64(math.Float32frombits(binary.BigEndian.Uint32(buf[pos : pos+4]))), pos + 4, n, nil
	default:
		rewindReaderBuf(br, pos, n)
		return 0, pos, n, r.fail(readTypeError(tag))
	}
}

func (r *Reader) decodeBoolFromBuffer(bb *bytes.Buffer, raw []byte, pos int) (value bool, nextPos int, err error) {
	if pos >= len(raw) {
		_ = bb.Next(pos)
		r.state.eof = true
		return false, pos, r.fail(r.sourceError("decode bool", io.EOF))
	}

	var tag = raw[pos]
	pos++
	switch tag {
	case 0xc2:
		return false, pos, nil
	case 0xc3:
		return true, pos, nil
	default:
		_ = bb.Next(pos)
		return false, pos, r.fail(readTypeError(tag))
	}
}

func (r *Reader) decodeBoolFromReaderBuf(br *bytes.Reader, buf *[256]byte, pos int, n int) (value bool, nextPos int, nextN int, err error) {
	if pos >= n && br.Len() > 0 {
		pos, n = refillReaderBuf(br, buf, pos, n)
	}

	if pos >= n {
		r.state.eof = true
		return false, pos, n, r.fail(r.sourceError("decode bool", io.EOF))
	}

	var tag = buf[pos]
	pos++
	switch tag {
	case 0xc2:
		return false, pos, n, nil
	case 0xc3:
		return true, pos, n, nil
	default:
		rewindReaderBuf(br, pos, n)
		return false, pos, n, r.fail(readTypeError(tag))
	}
}

func (r *Reader) decodeStringFromReaderBuf(br *bytes.Reader, buf *[256]byte, pos int, n int, maxPayload uint64) (value string, nextPos int, nextN int, err error) {
	if pos < n {
		var tag = buf[pos]
		if tag >= 0xa0 && tag <= 0xbf {
			var length = int(tag & 0x1f)
			if uint64(length) <= maxPayload && n-pos-1 >= length {
				var start = pos + 1
				return string(buf[start : start+length]), start + length, n, nil
			}
		}
	}

	if n-pos < 5 && br.Len() > 0 {
		pos, n = refillReaderBuf(br, buf, pos, n)
	}

	if pos >= n {
		r.state.eof = true
		return "", pos, n, r.fail(r.sourceError("decode string", io.EOF))
	}

	var (
		tag    = buf[pos]
		length uint64
		step   int
	)

	pos++
	if tag >= 0xa0 && tag <= 0xbf {
		length = uint64(tag & 0x1f)
	} else {
		if length, step, err = decodeStringHeaderBytes(tag, buf[pos:n]); err != nil {
			if errors.Is(err, io.ErrUnexpectedEOF) {
				r.state.eof = true
				return "", pos, n, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
			}

			rewindReaderBuf(br, pos, n)
			return "", pos, n, r.fail(err)
		}

		pos += step
	}

	if length > maxPayload {
		rewindReaderBuf(br, pos, n)
		return "", pos, n, r.fail(ErrLimitExceeded)
	}

	if length > uint64(^uint(0)>>1) {
		rewindReaderBuf(br, pos, n)
		return "", pos, n, r.fail(ErrOverflow)
	}

	if length == 0 {
		return "", pos, n, nil
	}

	if uint64(n-pos) >= length {
		var size = int(length)
		value = string(buf[pos : pos+size])
		return value, pos + size, n, nil
	}

	rewindReaderBuf(br, pos, n)
	if uint64(br.Len()) < length {
		_, _ = br.Seek(0, io.SeekEnd)
		r.state.eof = true
		return "", 0, 0, r.fail(r.sourceError("decode string", io.ErrUnexpectedEOF))
	}

	var tmp []byte
	if length <= payloadBufferSize {
		tmp = r.payloadBuffer(int(length))
	} else {
		tmp = make([]byte, int(length))
	}

	_, _ = br.Read(tmp)
	return string(tmp), 0, 0, nil
}
