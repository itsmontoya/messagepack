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
	payloadBufferSize         = 32768
	stageInitialSize          = 512
	stageMaxSize              = 4096
	batchIntChunkElems        = 64
	batchMapGrowElems         = 64
	batchStagingSliceMaxElems = 256
)

// NewWriter attaches a Writer to dst without taking ownership or buffering output.
// A nil interface leaves the Writer unattached until Reset supplies a destination.
func NewWriter(dst io.Writer) (out *Writer) {
	var w Writer
	w.Reset(dst)
	return &w
}

// Writer writes typed MessagePack values to a caller-owned writer.
// Its zero value is unattached. Initialized copies share output and failure state.
// I/O failures remain terminal until Reset; shared instances must not be used concurrently.
type Writer struct {
	state *writerState
}

// Reset attaches dst and clears the shared failure without flushing or closing.
// It cannot repair a partial message; callers must supply a known value boundary.
func (w *Writer) Reset(dst io.Writer) {
	if w.state == nil {
		w.state = newWriterState()
	}

	var s = w.state
	if s.bufferWriter != nil && s.writer != s.bufferWriter {
		if s.bufferWriter.Len() > 0 && s.writer != nil && s.err == nil {
			_ = w.flushStaged("reset writer")
		} else {
			s.bufferWriter.Reset()
		}
	}

	s.writer = dst
	s.bufferWriter, _ = dst.(*bytes.Buffer)
	s.err = nil
}

func (w *Writer) resetWithState(state *writerState, dst io.Writer) {
	w.state = state
	w.Reset(dst)
}

// EncodeNil writes a nil value, preserving the distinction from empty payloads.
func (w *Writer) EncodeNil() (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		if buf.Available() >= 1 {
			_ = buf.WriteByte(0xc0)
			return nil
		}

		return w.writeBufferByte("encode nil", 0xc0)
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	s.scratch[0] = 0xc0
	_, err = w.writeReady("encode nil", s.scratch[:1])
	return err
}

// EncodeBool writes value without buffering output for later operations.
func (w *Writer) EncodeBool(value bool) (err error) {
	var (
		s        = w.state
		tag byte = 0xc2
	)

	if value {
		tag = 0xc3
	}

	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		if buf.Available() >= 1 {
			_ = buf.WriteByte(tag)
			return nil
		}

		return w.writeBufferByte("encode bool", tag)
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	s.scratch[0] = tag
	_, err = w.writeReady("encode bool", s.scratch[:1])
	return err
}

// EncodeInt64 writes the smallest integer representation of value.
// Nonnegative values encode identically to EncodeUint64.
func (w *Writer) EncodeInt64(value int64) (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		if value >= -32 && value <= 127 {
			if buf.Available() >= 1 {
				_ = buf.WriteByte(byte(value))
				return nil
			}

			return w.writeBufferByte("encode int64", byte(value))
		}

		if buf.Available() >= 9 {
			var (
				dst = buf.AvailableBuffer()[:9]
				n   int
			)

			if value >= 0 {
				n = putUint64(dst, uint64(value))
			} else {
				n = putNegativeInt64(dst, value)
			}

			_, _ = buf.Write(dst[:n])
			return nil
		}

		return w.writeBufferInt64(buf, value)
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	if value >= 0 {
		return w.encodeUint64Ready("encode int64", uint64(value))
	}

	if value >= -32 {
		s.scratch[0] = byte(value)
		_, err = w.writeReady("encode int64", s.scratch[:1])
		return err
	}

	switch {
	case value >= math.MinInt8:
		s.scratch[0], s.scratch[1] = 0xd0, byte(value)
		_, err = w.writeReady("encode int64", s.scratch[:2])
		return err
	case value >= math.MinInt16:
		s.scratch[0] = 0xd1
		binary.BigEndian.PutUint16(s.scratch[1:3], uint16(value))
		_, err = w.writeReady("encode int64", s.scratch[:3])
		return err
	case value >= math.MinInt32:
		s.scratch[0] = 0xd2
		binary.BigEndian.PutUint32(s.scratch[1:5], uint32(value))
		_, err = w.writeReady("encode int64", s.scratch[:5])
		return err
	default:
		s.scratch[0] = 0xd3
		binary.BigEndian.PutUint64(s.scratch[1:9], uint64(value))
		_, err = w.writeReady("encode int64", s.scratch[:9])
		return err
	}
}

// EncodeUint64 writes the smallest integer representation of value.
func (w *Writer) EncodeUint64(value uint64) (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		if value <= 127 {
			if buf.Available() >= 1 {
				_ = buf.WriteByte(byte(value))
				return nil
			}

			return w.writeBufferByte("encode uint64", byte(value))
		}

		if buf.Available() >= 9 {
			var (
				dst = buf.AvailableBuffer()[:9]
				n   = putUint64(dst, value)
			)

			_, _ = buf.Write(dst[:n])
			return nil
		}

		return w.writeBufferUint64(buf, value)
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	return w.encodeUint64Ready("encode uint64", value)
}

// encodeUint64Ready preserves the operation context for both signed and unsigned callers.
func (w *Writer) encodeUint64Ready(operation string, value uint64) (err error) {
	var s = w.state
	switch {
	case value <= 127:
		s.scratch[0] = byte(value)
		_, err = w.writeReady(operation, s.scratch[:1])
		return err
	case value <= math.MaxUint8:
		s.scratch[0], s.scratch[1] = 0xcc, byte(value)
		_, err = w.writeReady(operation, s.scratch[:2])
		return err
	case value <= math.MaxUint16:
		s.scratch[0] = 0xcd
		binary.BigEndian.PutUint16(s.scratch[1:3], uint16(value))
		_, err = w.writeReady(operation, s.scratch[:3])
		return err
	case value <= math.MaxUint32:
		s.scratch[0] = 0xce
		binary.BigEndian.PutUint32(s.scratch[1:5], uint32(value))
		_, err = w.writeReady(operation, s.scratch[:5])
		return err
	default:
		s.scratch[0] = 0xcf
		binary.BigEndian.PutUint64(s.scratch[1:9], value)
		_, err = w.writeReady(operation, s.scratch[:9])
		return err
	}
}

// EncodeFloat32 preserves value's float32 width and bits, including NaN payloads.
func (w *Writer) EncodeFloat32(value float32) (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		if buf.Available() >= 5 {
			var dst = buf.AvailableBuffer()[:5]
			dst[0] = 0xca
			binary.BigEndian.PutUint32(dst[1:5], math.Float32bits(value))
			_, _ = buf.Write(dst)
			return nil
		}

		return w.writeBufferFloat32(buf, value)
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	s.scratch[0] = 0xca
	binary.BigEndian.PutUint32(s.scratch[1:5], math.Float32bits(value))
	_, err = w.writeReady("encode float32", s.scratch[:5])
	return err
}

// EncodeFloat64 preserves value's float64 width and bits, including NaN payloads.
func (w *Writer) EncodeFloat64(value float64) (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		if buf.Available() >= 9 {
			var dst = buf.AvailableBuffer()[:9]
			dst[0] = 0xcb
			binary.BigEndian.PutUint64(dst[1:9], math.Float64bits(value))
			_, _ = buf.Write(dst)
			return nil
		}

		return w.writeBufferFloat64(buf, value)
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	s.scratch[0] = 0xcb
	binary.BigEndian.PutUint64(s.scratch[1:9], math.Float64bits(value))
	_, err = w.writeReady("encode float64", s.scratch[:9])
	return err
}

// EncodeArrayHeader writes only the header for count elements.
// Callers encode the children explicitly; this method does not validate them.
func (w *Writer) EncodeArrayHeader(count uint32) (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		if count <= 15 {
			if buf.Available() >= 1 {
				_ = buf.WriteByte(0x90 | byte(count))
				return nil
			}

			return w.writeBufferByte("encode array header", 0x90|byte(count))
		}

		return w.writeBufferArrayHeader(count)
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	if count <= 15 {
		s.scratch[0] = 0x90 | byte(count)
		_, err = w.writeReady("encode array header", s.scratch[:1])
		return err
	}

	if count <= math.MaxUint16 {
		s.scratch[0] = 0xdc
		binary.BigEndian.PutUint16(s.scratch[1:3], uint16(count))
		_, err = w.writeReady("encode array header", s.scratch[:3])
		return err
	}

	s.scratch[0] = 0xdd
	binary.BigEndian.PutUint32(s.scratch[1:5], count)
	_, err = w.writeReady("encode array header", s.scratch[:5])
	return err
}

// EncodeMapHeader writes only the header for count key/value pairs.
// Callers encode both the keys and values explicitly.
func (w *Writer) EncodeMapHeader(count uint32) (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		if count <= 15 {
			if buf.Available() >= 1 {
				_ = buf.WriteByte(0x80 | byte(count))
				return nil
			}

			return w.writeBufferByte("encode map header", 0x80|byte(count))
		}

		return w.writeBufferMapHeader(count)
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	if count <= 15 {
		s.scratch[0] = 0x80 | byte(count)
		_, err = w.writeReady("encode map header", s.scratch[:1])
		return err
	}

	if count <= math.MaxUint16 {
		s.scratch[0] = 0xde
		binary.BigEndian.PutUint16(s.scratch[1:3], uint16(count))
		_, err = w.writeReady("encode map header", s.scratch[:3])
		return err
	}

	s.scratch[0] = 0xdf
	binary.BigEndian.PutUint32(s.scratch[1:5], count)
	_, err = w.writeReady("encode map header", s.scratch[:5])
	return err
}

// EncodeString preserves value's bytes without UTF-8 validation or normalization.
// It writes bounded chunks and retains no reference to value after returning.
func (w *Writer) EncodeString(value string) (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		var length = len(value)
		if uint64(length) > math.MaxUint32 {
			return ErrOverflow
		}

		if length <= 31 && buf.Available() >= 1+length {
			var dst = buf.AvailableBuffer()[:1+length]
			dst[0] = 0xa0 | byte(length)
			copy(dst[1:], value)
			_, _ = buf.Write(dst)
			return nil
		}

		if s.writer != buf {
			if length > stageMaxSize-5 {
				if err = w.flushStaged("encode string"); err != nil {
					return err
				}
			} else {
				if buf.Len() > stageMaxSize-5-length {
					if err = w.flushStaged("encode string"); err != nil {
						return err
					}
				}

				w.writeBufferString(value)
				return nil
			}
		} else {
			w.writeBufferString(value)
			return nil
		}
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	if uint64(len(value)) > math.MaxUint32 {
		return ErrOverflow
	}

	var (
		headerLen int
		n         int
	)

	switch {
	case len(value) <= 31:
		s.scratch[0] = 0xa0 | byte(len(value))
		headerLen = 1
	case len(value) <= math.MaxUint8:
		s.scratch[0], s.scratch[1] = 0xd9, byte(len(value))
		headerLen = 2
	case len(value) <= math.MaxUint16:
		s.scratch[0] = 0xda
		binary.BigEndian.PutUint16(s.scratch[1:3], uint16(len(value)))
		headerLen = 3
	default:
		s.scratch[0] = 0xdb
		binary.BigEndian.PutUint32(s.scratch[1:5], uint32(len(value)))
		headerLen = 5
	}

	n, err = s.writer.Write(s.scratch[:headerLen])
	if err != nil || n != headerLen {
		if err == nil {
			err = io.ErrShortWrite
		}

		return w.destinationError("encode string", err)
	}

	if len(value) == 0 {
		return nil
	}

	if len(value) <= len(s.scratch) {
		copy(s.scratch[:], value)
		n, err = s.writer.Write(s.scratch[:len(value)])
	} else if sw, ok := s.writer.(io.StringWriter); ok {
		if len(value) > payloadBufferSize {
			return w.writeStringChunks("encode string", sw, value)
		}

		n, err = sw.WriteString(value)
	} else if len(value) <= payloadBufferSize {
		var buffer = w.payloadBuffer(len(value))
		copy(buffer, value)
		n, err = s.writer.Write(buffer)
	} else {
		var buffer = w.payloadBuffer(payloadBufferSize)
		for len(value) > 0 {
			n = copy(buffer, value)
			if _, err = w.writeReady("encode string", buffer[:n]); err != nil {
				return err
			}

			value = value[n:]
		}
		return nil
	}

	if err == nil && n == len(value) {
		return nil
	}

	if err == nil {
		err = io.ErrShortWrite
	}

	return w.destinationError("encode string", err)
}

// EncodeBytes writes value as binary in bounded chunks; nil means empty binary.
// Use EncodeNil for nil. No input storage is retained after returning.
func (w *Writer) EncodeBytes(value []byte) (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		var length = len(value)
		if uint64(length) > math.MaxUint32 {
			return ErrOverflow
		}

		if length <= math.MaxUint8 && buf.Available() >= 2+length {
			var dst = buf.AvailableBuffer()[:2+length]
			dst[0] = 0xc4
			dst[1] = byte(length)
			copy(dst[2:], value)
			_, _ = buf.Write(dst)
			return nil
		}

		if s.writer != buf {
			if length > stageMaxSize-5 {
				if err = w.flushStaged("encode bytes"); err != nil {
					return err
				}
			} else {
				if buf.Len() > stageMaxSize-5-length {
					if err = w.flushStaged("encode bytes"); err != nil {
						return err
					}
				}

				w.writeBufferBytes(buf, value)
				return nil
			}
		} else {
			w.writeBufferBytes(buf, value)
			return nil
		}
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	if uint64(len(value)) > math.MaxUint32 {
		return ErrOverflow
	}

	if err = w.writePayloadHeaderReady("encode bytes", uint64(len(value)), false); err != nil {
		return err
	}

	for len(value) > 0 {
		var size = len(value)
		if size > payloadBufferSize {
			size = payloadBufferSize
		}

		if _, err = w.writeReady("encode bytes", value[:size]); err != nil {
			return err
		}

		value = value[size:]
	}
	return nil
}

// EncodeStringFrom writes exactly length source bytes as a byte-preserving string.
// The returned n counts destination-accepted payload bytes, excluding the header.
// Zero length permits nil src; early EOF fails and extra source bytes remain unread.
// Failures after output remain terminal until Reset.
func (w *Writer) EncodeStringFrom(length uint64, src io.Reader) (n uint64, err error) {
	return w.encodeFrom("encode string from", length, src, true)
}

// EncodeBytesFrom writes exactly length source bytes as binary using bounded memory.
// The returned n counts destination-accepted payload bytes, excluding the header.
// Zero length permits nil src; early EOF fails and extra source bytes remain unread.
// Failures after output remain terminal until Reset.
func (w *Writer) EncodeBytesFrom(length uint64, src io.Reader) (n uint64, err error) {
	return w.encodeFrom("encode bytes from", length, src, false)
}

func (w *Writer) writeBufferPayloadHeader(length uint64, isString bool) {
	var buf = w.state.bufferWriter
	if isString {
		switch {
		case length <= 31:
			_ = buf.WriteByte(0xa0 | byte(length))
		case length <= math.MaxUint8:
			w.state.scratch[0], w.state.scratch[1] = 0xd9, byte(length)
			_, _ = buf.Write(w.state.scratch[:2])
		case length <= math.MaxUint16:
			w.state.scratch[0] = 0xda
			binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(length))
			_, _ = buf.Write(w.state.scratch[:3])
		default:
			w.state.scratch[0] = 0xdb
			binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(length))
			_, _ = buf.Write(w.state.scratch[:5])
		}
		return
	}

	switch {
	case length <= math.MaxUint8:
		w.state.scratch[0], w.state.scratch[1] = 0xc4, byte(length)
		_, _ = buf.Write(w.state.scratch[:2])
	case length <= math.MaxUint16:
		w.state.scratch[0] = 0xc5
		binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(length))
		_, _ = buf.Write(w.state.scratch[:3])
	default:
		w.state.scratch[0] = 0xc6
		binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(length))
		_, _ = buf.Write(w.state.scratch[:5])
	}
}

func (w *Writer) writePayloadHeader(operation string, length uint64, isString bool) (err error) {
	if err = w.ready(); err != nil {
		return err
	}

	if length > math.MaxUint32 {
		return ErrOverflow
	}

	if w.state.bufferWriter != nil {
		w.writeBufferPayloadHeader(length, isString)
		return nil
	}

	return w.writePayloadHeaderReady(operation, length, isString)
}

func (w *Writer) writePayloadHeaderReady(operation string, length uint64, isString bool) (err error) {
	if isString {
		switch {
		case length <= 31:
			w.state.scratch[0] = 0xa0 | byte(length)
			_, err = w.writeReady(operation, w.state.scratch[:1])
			return err
		case length <= math.MaxUint8:
			w.state.scratch[0], w.state.scratch[1] = 0xd9, byte(length)
			_, err = w.writeReady(operation, w.state.scratch[:2])
			return err
		case length <= math.MaxUint16:
			w.state.scratch[0] = 0xda
			binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(length))
			_, err = w.writeReady(operation, w.state.scratch[:3])
			return err
		default:
			w.state.scratch[0] = 0xdb
			binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(length))
			_, err = w.writeReady(operation, w.state.scratch[:5])
			return err
		}
	}

	switch {
	case length <= math.MaxUint8:
		w.state.scratch[0], w.state.scratch[1] = 0xc4, byte(length)
		_, err = w.writeReady(operation, w.state.scratch[:2])
		return err
	case length <= math.MaxUint16:
		w.state.scratch[0] = 0xc5
		binary.BigEndian.PutUint16(w.state.scratch[1:3], uint16(length))
		_, err = w.writeReady(operation, w.state.scratch[:3])
		return err
	default:
		w.state.scratch[0] = 0xc6
		binary.BigEndian.PutUint32(w.state.scratch[1:5], uint32(length))
		_, err = w.writeReady(operation, w.state.scratch[:5])
		return err
	}
}

func (w *Writer) writeStringChunks(operation string, dst io.StringWriter, value string) (err error) {
	if len(value) <= payloadBufferSize {
		var n int
		n, err = dst.WriteString(value)
		if err == nil && n == len(value) {
			return nil
		}

		if err == nil {
			err = io.ErrShortWrite
		}

		return w.destinationError(operation, err)
	}

	for len(value) > 0 {
		var (
			size = len(value)
			n    int
		)

		if size > payloadBufferSize {
			size = payloadBufferSize
		}

		n, err = dst.WriteString(value[:size])
		if err == nil && n != size {
			err = io.ErrShortWrite
		}

		if err != nil {
			return w.destinationError(operation, err)
		}

		value = value[size:]
	}
	return nil
}

func (w *Writer) encodeFrom(operation string, length uint64, src io.Reader, isString bool) (n uint64, err error) {
	if err = w.ready(); err != nil {
		return 0, err
	}

	if length > math.MaxUint32 {
		return 0, ErrOverflow
	}

	if length > 0 && src == nil {
		return 0, ErrInvalidArgument
	}

	if w.state.bufferWriter != nil {
		if w.state.writer != w.state.bufferWriter {
			if err = w.flushStaged(operation); err != nil {
				return 0, err
			}

			if err = w.writePayloadHeaderReady(operation, length, isString); err != nil {
				return 0, err
			}
		} else {
			w.writeBufferPayloadHeader(length, isString)
		}
	} else if err = w.writePayloadHeaderReady(operation, length, isString); err != nil {
		return 0, err
	}

	return w.copyPayloadFrom(operation, length, src)
}

func (w *Writer) copyPayloadFrom(operation string, remaining uint64, src io.Reader) (n uint64, err error) {
	var (
		read    int
		written int
		empty   int
		readErr error
		chunk   []byte
	)

	for remaining > 0 {
		chunk = w.payloadBuffer(payloadBufferSize)
		if remaining < uint64(len(chunk)) {
			chunk = chunk[:int(remaining)]
		}

		read, readErr = src.Read(chunk)
		if read > 0 {
			if w.state.bufferWriter != nil && w.state.writer == w.state.bufferWriter {
				written, _ = w.state.bufferWriter.Write(chunk[:read])
			} else {
				written, err = w.writeReady(operation, chunk[:read])
			}

			n += uint64(written)
			if err != nil {
				return n, err
			}

			remaining -= uint64(read)
			empty = 0
		}

		if errors.Is(readErr, io.EOF) {
			if remaining == 0 {
				return n, nil
			}

			readErr = io.ErrUnexpectedEOF
		}

		if readErr != nil {
			return n, w.sourceError(operation, readErr)
		}

		if read == 0 {
			empty++
			if empty == maximumConsecutiveEmptyReads {
				return n, w.sourceError(operation, io.ErrNoProgress)
			}
		}
	}
	return n, nil
}

func (w *Writer) payloadBuffer(size int) (buffer []byte) {
	if size <= 0 {
		return nil
	}

	var buf = w.state.buffer
	if len(buf) < size {
		buf = make([]byte, size)
		w.state.buffer = buf
	}

	return buf[:size]
}

func (w *Writer) sourceError(operation string, err error) (out error) {
	w.state.err = fmt.Errorf("messagepack: %s source: %w", operation, err)
	return w.state.err
}

func (w *Writer) destinationError(operation string, err error) (out error) {
	w.state.err = fmt.Errorf("messagepack: %s destination: %w", operation, err)
	return w.state.err
}

func (w *Writer) readyBuffer() (buf *bytes.Buffer) {
	var s = w.state
	if s == nil || s.err != nil {
		return nil
	}

	return s.bufferWriter
}

func (w *Writer) ready() (err error) {
	if w.state == nil {
		return ErrUninitialized
	}

	if w.state.err != nil {
		return w.state.err
	}

	if w.state.writer == nil {
		return ErrUninitialized
	}

	return nil
}

func (w *Writer) writeByte(operation string, value byte) (err error) {
	if err = w.ready(); err != nil {
		return err
	}

	if w.state.bufferWriter != nil {
		return w.writeBufferByte(operation, value)
	}

	w.state.scratch[0] = value
	var n int
	n, err = w.state.writer.Write(w.state.scratch[:1])
	if err == nil && n == 1 {
		return nil
	}

	if err == nil {
		err = io.ErrShortWrite
	}

	return w.destinationError(operation, err)
}

func (w *Writer) write(operation string, src []byte) (n int, err error) {
	if err = w.ready(); err != nil {
		return 0, err
	}

	if w.state.bufferWriter != nil {
		n, _ = w.state.bufferWriter.Write(src)
		return n, nil
	}

	n, err = w.state.writer.Write(src)
	if err == nil && n == len(src) {
		return n, nil
	}

	if err == nil {
		err = io.ErrShortWrite
	}

	return n, w.destinationError(operation, err)
}

func (w *Writer) writeReady(operation string, src []byte) (n int, err error) {
	n, err = w.state.writer.Write(src)
	if err == nil && n == len(src) {
		return n, nil
	}

	if err == nil {
		err = io.ErrShortWrite
	}

	return n, w.destinationError(operation, err)
}

func (w *Writer) writeStagedBytes(operation string, data []byte) (err error) {
	for len(data) > 0 {
		var size = len(data)
		if size > payloadBufferSize {
			size = payloadBufferSize
		}

		if _, err = w.writeReady(operation, data[:size]); err != nil {
			return err
		}

		data = data[size:]
	}
	return nil
}

func (w *Writer) flushStaged(operation string) (err error) {
	var s = w.state
	if s == nil || s.bufferWriter == nil || s.writer == s.bufferWriter {
		return nil
	}

	var buf = s.bufferWriter
	if buf.Len() == 0 {
		return nil
	}

	if s.err != nil {
		buf.Reset()
		return s.err
	}

	if s.writer == nil {
		buf.Reset()
		return ErrUninitialized
	}

	err = w.writeStagedBytes(operation, buf.Bytes())
	buf.Reset()
	return err
}

func (w *Writer) writeBufferByte(operation string, value byte) (err error) {
	var (
		s   = w.state
		buf = s.bufferWriter
	)

	if s.writer != buf && buf.Len() >= stageMaxSize {
		if err = w.flushStaged(operation); err != nil {
			return err
		}
	}

	_ = buf.WriteByte(value)
	return nil
}

// writeEncoded emits cached wire fragments using the same bounded output requests.
func (w *Writer) writeEncoded(src []byte) (err error) {
	var s = w.state
	if s == nil {
		return ErrUninitialized
	}

	if s.err != nil {
		return s.err
	}

	if buf := s.bufferWriter; buf != nil {
		if s.writer != buf {
			if len(src) > stageMaxSize {
				if err = w.flushStaged("encode cached prefix"); err != nil {
					return err
				}
			} else {
				if buf.Len() > stageMaxSize-len(src) {
					if err = w.flushStaged("encode cached prefix"); err != nil {
						return err
					}
				}

				_, _ = buf.Write(src)
				return nil
			}
		} else {
			_, _ = buf.Write(src)
			return nil
		}
	}

	if s.writer == nil {
		return ErrUninitialized
	}

	for len(src) > 0 {
		var size = len(src)
		if size > payloadBufferSize {
			size = payloadBufferSize
		}

		if _, err = w.writeReady("encode cached prefix", src[:size]); err != nil {
			return err
		}

		src = src[size:]
	}
	return nil
}

func arrayHeaderLen(count uint32) (n int) {
	if count <= 15 {
		return 1
	}

	if count <= math.MaxUint16 {
		return 3
	}

	return 5
}

func putArrayHeader(dst []byte, count uint32) (n int) {
	if count <= 15 {
		dst[0] = 0x90 | byte(count)
		return 1
	}

	if count <= math.MaxUint16 {
		dst[0] = 0xdc
		binary.BigEndian.PutUint16(dst[1:3], uint16(count))
		return 3
	}

	dst[0] = 0xdd
	binary.BigEndian.PutUint32(dst[1:5], count)
	return 5
}

func (w *Writer) writeBufferArrayHeader(count uint32) (err error) {
	var (
		s   = w.state
		buf = s.bufferWriter
	)

	if count <= 15 {
		if buf.Available() >= 1 {
			_ = buf.WriteByte(0x90 | byte(count))
			return nil
		}

		return w.writeBufferByte("encode array header", 0x90|byte(count))
	}

	if s.writer != buf && buf.Available() < 5 && buf.Len() > stageMaxSize-5 {
		if err = w.flushStaged("encode array header"); err != nil {
			return err
		}
	}

	if buf.Available() >= 5 {
		var (
			dst = buf.AvailableBuffer()[:5]
			n   = putArrayHeader(dst, count)
		)

		_, _ = buf.Write(dst[:n])
		return nil
	}

	var n = putArrayHeader(s.scratch[:5], count)
	_, _ = buf.Write(s.scratch[:n])
	return nil
}

func (w *Writer) writeBufferMapHeader(count uint32) (err error) {
	var (
		s   = w.state
		buf = s.bufferWriter
	)

	if count <= 15 {
		if buf.Available() >= 1 {
			_ = buf.WriteByte(0x80 | byte(count))
			return nil
		}

		return w.writeBufferByte("encode map header", 0x80|byte(count))
	}

	if s.writer != buf && buf.Available() < 5 && buf.Len() > stageMaxSize-5 {
		if err = w.flushStaged("encode map header"); err != nil {
			return err
		}
	}

	if buf.Available() >= 5 {
		var (
			dst = buf.AvailableBuffer()[:5]
			n   = putMapHeader(dst, count)
		)

		_, _ = buf.Write(dst[:n])
		return nil
	}

	var n = putMapHeader(s.scratch[:5], count)
	_, _ = buf.Write(s.scratch[:n])
	return nil
}

func (w *Writer) writeBufferUint64(buf *bytes.Buffer, value uint64) (err error) {
	if w.state.writer != buf && buf.Len() > stageMaxSize-9 {
		if err = w.flushStaged("encode uint64"); err != nil {
			return err
		}
	}

	if buf.Available() >= 9 {
		var (
			dst = buf.AvailableBuffer()[:9]
			n   = putUint64(dst, value)
		)

		_, _ = buf.Write(dst[:n])
		return nil
	}

	var n = putUint64(w.state.scratch[:9], value)
	_, _ = buf.Write(w.state.scratch[:n])
	return nil
}

func (w *Writer) writeBufferInt64(buf *bytes.Buffer, value int64) (err error) {
	if w.state.writer != buf && buf.Len() > stageMaxSize-9 {
		if err = w.flushStaged("encode int64"); err != nil {
			return err
		}
	}

	if buf.Available() >= 9 {
		var (
			dst = buf.AvailableBuffer()[:9]
			n   int
		)

		if value >= 0 {
			n = putUint64(dst, uint64(value))
		} else {
			n = putNegativeInt64(dst, value)
		}

		_, _ = buf.Write(dst[:n])
		return nil
	}

	var n int
	if value >= 0 {
		n = putUint64(w.state.scratch[:9], uint64(value))
	} else {
		n = putNegativeInt64(w.state.scratch[:9], value)
	}

	_, _ = buf.Write(w.state.scratch[:n])
	return nil
}

func (w *Writer) writeBufferFloat32(buf *bytes.Buffer, value float32) (err error) {
	if w.state.writer != buf && buf.Len() > stageMaxSize-5 {
		if err = w.flushStaged("encode float32"); err != nil {
			return err
		}
	}

	if buf.Available() >= 5 {
		var dst = buf.AvailableBuffer()[:5]
		_ = putFloat32(dst, value)
		_, _ = buf.Write(dst)
		return nil
	}

	_ = putFloat32(w.state.scratch[:5], value)
	_, _ = buf.Write(w.state.scratch[:5])
	return nil
}

func (w *Writer) writeBufferFloat64(buf *bytes.Buffer, value float64) (err error) {
	if w.state.writer != buf && buf.Len() > stageMaxSize-9 {
		if err = w.flushStaged("encode float64"); err != nil {
			return err
		}
	}

	if buf.Available() >= 9 {
		var dst = buf.AvailableBuffer()[:9]
		_ = putFloat64(dst, value)
		_, _ = buf.Write(dst)
		return nil
	}

	_ = putFloat64(w.state.scratch[:9], value)
	_, _ = buf.Write(w.state.scratch[:9])
	return nil
}

func (w *Writer) writeBufferBytes(buf *bytes.Buffer, value []byte) {
	var length = len(value)
	if length <= math.MaxInt-5 {
		var need = binHeaderLen(length) + length
		if buf.Available() < need {
			buf.Grow(need)
		}

		var dst = buf.AvailableBuffer()[:need]
		_ = putBytes(dst, value)
		_, _ = buf.Write(dst)
		return
	}

	w.writeBufferPayloadHeader(uint64(length), false)
	if length > 0 {
		_, _ = buf.Write(value)
	}
}

func (w *Writer) encodeBufferBoolSlice(value []bool) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x90)
		return
	}

	var (
		count     = uint32(len(value))
		headerLen = arrayHeaderLen(count)
	)

	if len(value) > math.MaxInt-headerLen {
		w.writeBufferArrayHeader(count)
		for _, item := range value {
			var tag byte = 0xc2
			if item {
				tag = 0xc3
			}

			_ = buf.WriteByte(tag)
		}
		return
	}

	var total = headerLen + len(value)
	buf.Grow(total)
	var (
		dst = buf.AvailableBuffer()[:total]
		pos = putArrayHeader(dst, count)
		out = dst[pos:]
	)

	if len(out) >= len(value) {
		for index, item := range value {
			var tag byte = 0xc2
			if item {
				tag = 0xc3
			}

			out[index] = tag
		}
	}

	_, _ = buf.Write(dst)
}

func (w *Writer) encodeBufferFloat64Slice(value []float64) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x90)
		return
	}

	var (
		count     = uint32(len(value))
		headerLen = arrayHeaderLen(count)
	)

	if len(value) > (math.MaxInt-headerLen)/9 {
		w.writeBufferArrayHeader(count)
		for _, item := range value {
			w.state.scratch[0] = 0xcb
			binary.BigEndian.PutUint64(w.state.scratch[1:9], math.Float64bits(item))
			_, _ = buf.Write(w.state.scratch[:9])
		}
		return
	}

	var total = headerLen + len(value)*9
	buf.Grow(total)
	var (
		dst = buf.AvailableBuffer()[:total]
		pos = putArrayHeader(dst, count)
		out = dst[pos:]
	)

	for _, item := range value {
		if len(out) < 9 {
			break
		}

		out[0] = 0xcb
		binary.BigEndian.PutUint64(out[1:9], math.Float64bits(item))
		out = out[9:]
	}
	_, _ = buf.Write(dst)
}

func (w *Writer) encodeBufferInt64Slice(value []int64) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x90)
		return
	}

	var (
		count     = uint32(len(value))
		headerLen = arrayHeaderLen(count)
		first     = len(value)
	)

	if first > batchIntChunkElems {
		first = batchIntChunkElems
	}

	buf.Grow(headerLen + first*9)
	var (
		dst = buf.AvailableBuffer()
		pos = putArrayHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for index := 0; index < len(value); {
		var chunk = (len(dst) - pos) / 9
		if chunk == 0 {
			_, _ = buf.Write(dst[:pos])
			var remaining = len(value) - index
			if remaining > batchIntChunkElems {
				remaining = batchIntChunkElems
			}

			buf.Grow(remaining * 9)
			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			pos = 0
			chunk = len(dst) / 9
		}

		var end = index + chunk
		if end > len(value) {
			end = len(value)
		}

		for _, item := range value[index:end] {
			if item >= -32 && item <= 127 {
				dst[pos] = byte(item)
				pos++
				continue
			}

			if item >= 0 {
				switch {
				case item <= math.MaxUint8:
					dst[pos] = 0xcc
					dst[pos+1] = byte(item)
					pos += 2
				case item <= math.MaxUint16:
					dst[pos] = 0xcd
					binary.BigEndian.PutUint16(dst[pos+1:pos+3], uint16(item))
					pos += 3
				case item <= math.MaxUint32:
					dst[pos] = 0xce
					binary.BigEndian.PutUint32(dst[pos+1:pos+5], uint32(item))
					pos += 5
				default:
					dst[pos] = 0xcf
					binary.BigEndian.PutUint64(dst[pos+1:pos+9], uint64(item))
					pos += 9
				}
				continue
			}

			switch {
			case item >= math.MinInt8:
				dst[pos] = 0xd0
				dst[pos+1] = byte(item)
				pos += 2
			case item >= math.MinInt16:
				dst[pos] = 0xd1
				binary.BigEndian.PutUint16(dst[pos+1:pos+3], uint16(item))
				pos += 3
			case item >= math.MinInt32:
				dst[pos] = 0xd2
				binary.BigEndian.PutUint32(dst[pos+1:pos+5], uint32(item))
				pos += 5
			default:
				dst[pos] = 0xd3
				binary.BigEndian.PutUint64(dst[pos+1:pos+9], uint64(item))
				pos += 9
			}
		}
		index = end
	}
	_, _ = buf.Write(dst[:pos])
}

func (w *Writer) encodeBufferIntSlice(value []int) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x90)
		return
	}

	var (
		count     = uint32(len(value))
		headerLen = arrayHeaderLen(count)
		first     = len(value)
	)

	if first > batchIntChunkElems {
		first = batchIntChunkElems
	}

	buf.Grow(headerLen + first*9)
	var (
		dst = buf.AvailableBuffer()
		pos = putArrayHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for index := 0; index < len(value); {
		var chunk = (len(dst) - pos) / 9
		if chunk == 0 {
			_, _ = buf.Write(dst[:pos])
			var remaining = len(value) - index
			if remaining > batchIntChunkElems {
				remaining = batchIntChunkElems
			}

			buf.Grow(remaining * 9)
			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			pos = 0
			chunk = len(dst) / 9
		}

		var end = index + chunk
		if end > len(value) {
			end = len(value)
		}

		for _, raw := range value[index:end] {
			var item = int64(raw)
			if item >= -32 && item <= 127 {
				dst[pos] = byte(item)
				pos++
				continue
			}

			if item >= 0 {
				switch {
				case item <= math.MaxUint8:
					dst[pos] = 0xcc
					dst[pos+1] = byte(item)
					pos += 2
				case item <= math.MaxUint16:
					dst[pos] = 0xcd
					binary.BigEndian.PutUint16(dst[pos+1:pos+3], uint16(item))
					pos += 3
				case item <= math.MaxUint32:
					dst[pos] = 0xce
					binary.BigEndian.PutUint32(dst[pos+1:pos+5], uint32(item))
					pos += 5
				default:
					dst[pos] = 0xcf
					binary.BigEndian.PutUint64(dst[pos+1:pos+9], uint64(item))
					pos += 9
				}
				continue
			}

			switch {
			case item >= math.MinInt8:
				dst[pos] = 0xd0
				dst[pos+1] = byte(item)
				pos += 2
			case item >= math.MinInt16:
				dst[pos] = 0xd1
				binary.BigEndian.PutUint16(dst[pos+1:pos+3], uint16(item))
				pos += 3
			case item >= math.MinInt32:
				dst[pos] = 0xd2
				binary.BigEndian.PutUint32(dst[pos+1:pos+5], uint32(item))
				pos += 5
			default:
				dst[pos] = 0xd3
				binary.BigEndian.PutUint64(dst[pos+1:pos+9], uint64(item))
				pos += 9
			}
		}
		index = end
	}
	_, _ = buf.Write(dst[:pos])
}

func (w *Writer) encodeBufferUint64Slice(value []uint64) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x90)
		return
	}

	var (
		count     = uint32(len(value))
		headerLen = arrayHeaderLen(count)
		first     = len(value)
	)

	if first > batchIntChunkElems {
		first = batchIntChunkElems
	}

	buf.Grow(headerLen + first*9)
	var (
		dst = buf.AvailableBuffer()
		pos = putArrayHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for index := 0; index < len(value); {
		var chunk = (len(dst) - pos) / 9
		if chunk == 0 {
			_, _ = buf.Write(dst[:pos])
			var remaining = len(value) - index
			if remaining > batchIntChunkElems {
				remaining = batchIntChunkElems
			}

			buf.Grow(remaining * 9)
			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			pos = 0
			chunk = len(dst) / 9
		}

		var end = index + chunk
		if end > len(value) {
			end = len(value)
		}

		for _, item := range value[index:end] {
			switch {
			case item <= 127:
				dst[pos] = byte(item)
				pos++
			case item <= math.MaxUint8:
				dst[pos] = 0xcc
				dst[pos+1] = byte(item)
				pos += 2
			case item <= math.MaxUint16:
				dst[pos] = 0xcd
				binary.BigEndian.PutUint16(dst[pos+1:pos+3], uint16(item))
				pos += 3
			case item <= math.MaxUint32:
				dst[pos] = 0xce
				binary.BigEndian.PutUint32(dst[pos+1:pos+5], uint32(item))
				pos += 5
			default:
				dst[pos] = 0xcf
				binary.BigEndian.PutUint64(dst[pos+1:pos+9], item)
				pos += 9
			}
		}
		index = end
	}
	_, _ = buf.Write(dst[:pos])
}

func (w *Writer) encodeBufferStringSlice(value []string) (ok bool) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x90)
		return true
	}

	var (
		count = uint32(len(value))
		avail = buf.AvailableBuffer()
	)

	avail = avail[:cap(avail)]
	if w.state.writer != buf {
		if buf.Len() >= stageMaxSize {
			return false
		}

		var stageRem = stageMaxSize - buf.Len()
		if len(avail) > stageRem {
			avail = avail[:stageRem]
		}
	}

	if written, fitted := encodeStringSliceInto(avail, count, value); fitted {
		_, _ = buf.Write(avail[:written])
		return true
	}

	var total = arrayHeaderLen(count)
	for _, item := range value {
		var (
			itemLen   = len(item)
			headerLen int
		)

		if uint64(itemLen) > math.MaxUint32 {
			return false
		}

		switch {
		case itemLen <= 31:
			headerLen = 1
		case itemLen <= math.MaxUint8:
			headerLen = 2
		case itemLen <= math.MaxUint16:
			headerLen = 3
		default:
			headerLen = 5
		}

		if itemLen > math.MaxInt-headerLen || total > math.MaxInt-headerLen-itemLen {
			return false
		}

		total += headerLen + itemLen
	}

	if w.state.writer != buf && (total > stageMaxSize || buf.Len() > stageMaxSize-total) {
		return false
	}

	buf.Grow(total)
	var dst = buf.AvailableBuffer()[:total]
	_, _ = encodeStringSliceInto(dst, count, value)
	_, _ = buf.Write(dst)
	return true
}

func encodeStringSliceInto(dst []byte, count uint32, value []string) (written int, ok bool) {
	var headerLen = arrayHeaderLen(count)
	if len(dst) < headerLen {
		return 0, false
	}

	var rem = dst[putArrayHeader(dst, count):]
	for _, item := range value {
		var itemLen = len(item)
		if itemLen <= 31 {
			if len(rem) <= itemLen {
				return 0, false
			}

			rem[0] = 0xa0 | byte(itemLen)
			copy(rem[1:], item)
			rem = rem[1+itemLen:]
			continue
		}

		if itemLen <= math.MaxUint8 {
			if len(rem) < 2+itemLen {
				return 0, false
			}

			rem[0] = 0xd9
			rem[1] = byte(itemLen)
			copy(rem[2:], item)
			rem = rem[2+itemLen:]
			continue
		}

		if itemLen <= math.MaxUint16 {
			if len(rem) < 3+itemLen {
				return 0, false
			}

			rem[0] = 0xda
			binary.BigEndian.PutUint16(rem[1:3], uint16(itemLen))
			copy(rem[3:], item)
			rem = rem[3+itemLen:]
			continue
		}

		if uint64(itemLen) > math.MaxUint32 || len(rem) < 5 || itemLen > len(rem)-5 {
			return 0, false
		}

		rem[0] = 0xdb
		binary.BigEndian.PutUint32(rem[1:5], uint32(itemLen))
		copy(rem[5:], item)
		rem = rem[5+itemLen:]
	}
	return len(dst) - len(rem), true
}

func mapHeaderLen(count uint32) (n int) {
	if count <= 15 {
		return 1
	}

	if count <= math.MaxUint16 {
		return 3
	}

	return 5
}

func putMapHeader(dst []byte, count uint32) (n int) {
	if count <= 15 {
		dst[0] = 0x80 | byte(count)
		return 1
	}

	if count <= math.MaxUint16 {
		dst[0] = 0xde
		binary.BigEndian.PutUint16(dst[1:3], uint16(count))
		return 3
	}

	dst[0] = 0xdf
	binary.BigEndian.PutUint32(dst[1:5], count)
	return 5
}

func stringHeaderLen(length int) (n int) {
	if length <= 31 {
		return 1
	}

	if length <= math.MaxUint8 {
		return 2
	}

	if length <= math.MaxUint16 {
		return 3
	}

	return 5
}

func putString(dst []byte, value string) (n int) {
	var length = len(value)
	if length <= 31 {
		dst[0] = 0xa0 | byte(length)
		n = 1
	} else if length <= math.MaxUint8 {
		dst[0], dst[1] = 0xd9, byte(length)
		n = 2
	} else if length <= math.MaxUint16 {
		dst[0] = 0xda
		binary.BigEndian.PutUint16(dst[1:], uint16(length))
		n = 3
	} else {
		dst[0] = 0xdb
		binary.BigEndian.PutUint32(dst[1:], uint32(length))
		n = 5
	}

	return n + copy(dst[n:], value)
}

func uint64WireLen(value uint64) (n int) {
	switch {
	case value <= 127:
		return 1
	case value <= math.MaxUint8:
		return 2
	case value <= math.MaxUint16:
		return 3
	case value <= math.MaxUint32:
		return 5
	default:
		return 9
	}
}

func int64WireLen(value int64) (n int) {
	if value >= -32 && value <= 127 {
		return 1
	}

	if value >= 0 {
		return uint64WireLen(uint64(value))
	}

	switch {
	case value >= math.MinInt8:
		return 2
	case value >= math.MinInt16:
		return 3
	case value >= math.MinInt32:
		return 5
	default:
		return 9
	}
}

func putUint64(dst []byte, value uint64) (n int) {
	if value <= 127 {
		dst[0] = byte(value)
		return 1
	}

	if value <= math.MaxUint8 {
		dst[0] = 0xcc
		dst[1] = byte(value)
		return 2
	}

	if value <= math.MaxUint16 {
		dst[0] = 0xcd
		binary.BigEndian.PutUint16(dst[1:], uint16(value))
		return 3
	}

	if value <= math.MaxUint32 {
		dst[0] = 0xce
		binary.BigEndian.PutUint32(dst[1:], uint32(value))
		return 5
	}

	dst[0] = 0xcf
	binary.BigEndian.PutUint64(dst[1:], value)
	return 9
}

func putNegativeInt64(dst []byte, value int64) (n int) {
	if value >= -32 {
		dst[0] = byte(value)
		return 1
	}

	if value >= math.MinInt8 {
		dst[0] = 0xd0
		dst[1] = byte(value)
		return 2
	}

	if value >= math.MinInt16 {
		dst[0] = 0xd1
		binary.BigEndian.PutUint16(dst[1:], uint16(value))
		return 3
	}

	if value >= math.MinInt32 {
		dst[0] = 0xd2
		binary.BigEndian.PutUint32(dst[1:], uint32(value))
		return 5
	}

	dst[0] = 0xd3
	binary.BigEndian.PutUint64(dst[1:], uint64(value))
	return 9
}

func binHeaderLen(length int) (n int) {
	if length <= math.MaxUint8 {
		return 2
	}

	if length <= math.MaxUint16 {
		return 3
	}

	return 5
}

func putBytes(dst []byte, value []byte) (n int) {
	var length = len(value)
	if length <= math.MaxUint8 {
		dst[0], dst[1] = 0xc4, byte(length)
		n = 2
	} else if length <= math.MaxUint16 {
		dst[0] = 0xc5
		binary.BigEndian.PutUint16(dst[1:], uint16(length))
		n = 3
	} else {
		dst[0] = 0xc6
		binary.BigEndian.PutUint32(dst[1:], uint32(length))
		n = 5
	}

	return n + copy(dst[n:], value)
}

func putFloat32(dst []byte, value float32) (n int) {
	dst[0] = 0xca
	binary.BigEndian.PutUint32(dst[1:5], math.Float32bits(value))
	return 5
}

func putFloat64(dst []byte, value float64) (n int) {
	dst[0] = 0xcb
	binary.BigEndian.PutUint64(dst[1:9], math.Float64bits(value))
	return 9
}

func flushAndGrowBuffer(buf *bytes.Buffer, dst []byte, pos int, need int) (next []byte) {
	_, _ = buf.Write(dst[:pos])
	buf.Grow(need)
	next = buf.AvailableBuffer()
	return next[:cap(next)]
}

func (w *Writer) writeBufferString(value string) {
	var (
		buf    = w.state.bufferWriter
		length = len(value)
	)

	if length <= math.MaxInt-5 {
		var need = stringHeaderLen(length) + length
		if buf.Available() < need {
			buf.Grow(need)
		}

		var dst = buf.AvailableBuffer()[:need]
		_ = putString(dst, value)
		_, _ = buf.Write(dst)
		return
	}

	w.writeBufferPayloadHeader(uint64(length), true)
	if length > 0 {
		_, _ = buf.WriteString(value)
	}
}

func (w *Writer) encodeBufferMapStringString(value map[string]string) (err error) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x80)
		return nil
	}

	var (
		count     = uint32(len(value))
		headerLen = mapHeaderLen(count)
		initial   = len(value)
	)

	if initial > batchMapGrowElems {
		initial = batchMapGrowElems
	}

	if buf.Available() < headerLen+initial*2 {
		buf.Grow(headerLen + initial*24)
	}

	var (
		dst = buf.AvailableBuffer()
		pos = putMapHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for key, item := range value {
		var (
			keyLen  = len(key)
			itemLen = len(item)
		)

		if uint64(keyLen) > math.MaxUint32 {
			_, _ = buf.Write(dst[:pos])
			return ErrOverflow
		}

		if uint64(itemLen) > math.MaxUint32 {
			_, _ = buf.Write(dst[:pos])
			w.writeBufferString(key)
			return ErrOverflow
		}

		if keyLen > math.MaxInt-10 || itemLen > math.MaxInt-10-keyLen {
			_, _ = buf.Write(dst[:pos])
			w.writeBufferString(key)
			w.writeBufferString(item)
			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			pos = 0
			continue
		}

		var need = 10 + keyLen + itemLen
		if need > len(dst)-pos {
			need = stringHeaderLen(keyLen) + keyLen + stringHeaderLen(itemLen) + itemLen
			if need > len(dst)-pos {
				dst = flushAndGrowBuffer(buf, dst, pos, need)
				pos = 0
			}
		}

		pos += putString(dst[pos:], key)
		pos += putString(dst[pos:], item)
	}
	_, _ = buf.Write(dst[:pos])
	return nil
}

func (w *Writer) encodeBufferMapStringInt(value map[string]int) (err error) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x80)
		return nil
	}

	var (
		count     = uint32(len(value))
		headerLen = mapHeaderLen(count)
		initial   = len(value)
	)

	if initial > batchMapGrowElems {
		initial = batchMapGrowElems
	}

	if buf.Available() < headerLen+initial*2 {
		buf.Grow(headerLen + initial*16)
	}

	var (
		dst = buf.AvailableBuffer()
		pos = putMapHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for key, item := range value {
		var (
			keyLen = len(key)
			signed = int64(item)
		)

		if uint64(keyLen) > math.MaxUint32 {
			_, _ = buf.Write(dst[:pos])
			return ErrOverflow
		}

		if keyLen > math.MaxInt-14 {
			_, _ = buf.Write(dst[:pos])
			w.writeBufferString(key)
			var n int
			if signed >= 0 {
				n = putUint64(w.state.scratch[:9], uint64(signed))
			} else {
				n = putNegativeInt64(w.state.scratch[:9], signed)
			}

			_, _ = buf.Write(w.state.scratch[:n])
			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			pos = 0
			continue
		}

		var need = 14 + keyLen
		if need > len(dst)-pos {
			need = stringHeaderLen(keyLen) + keyLen + int64WireLen(signed)
			if need > len(dst)-pos {
				dst = flushAndGrowBuffer(buf, dst, pos, need)
				pos = 0
			}
		}

		pos += putString(dst[pos:], key)
		if signed >= 0 {
			pos += putUint64(dst[pos:], uint64(signed))
		} else {
			pos += putNegativeInt64(dst[pos:], signed)
		}
	}
	_, _ = buf.Write(dst[:pos])
	return nil
}

func (w *Writer) encodeBufferMapStringInt64(value map[string]int64) (err error) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x80)
		return nil
	}

	var (
		count     = uint32(len(value))
		headerLen = mapHeaderLen(count)
		initial   = len(value)
	)

	if initial > batchMapGrowElems {
		initial = batchMapGrowElems
	}

	if buf.Available() < headerLen+initial*2 {
		buf.Grow(headerLen + initial*16)
	}

	var (
		dst = buf.AvailableBuffer()
		pos = putMapHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for key, item := range value {
		var keyLen = len(key)
		if uint64(keyLen) > math.MaxUint32 {
			_, _ = buf.Write(dst[:pos])
			return ErrOverflow
		}

		if keyLen > math.MaxInt-14 {
			_, _ = buf.Write(dst[:pos])
			w.writeBufferString(key)
			var n int
			if item >= 0 {
				n = putUint64(w.state.scratch[:9], uint64(item))
			} else {
				n = putNegativeInt64(w.state.scratch[:9], item)
			}

			_, _ = buf.Write(w.state.scratch[:n])
			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			pos = 0
			continue
		}

		var need = 14 + keyLen
		if need > len(dst)-pos {
			need = stringHeaderLen(keyLen) + keyLen + int64WireLen(item)
			if need > len(dst)-pos {
				dst = flushAndGrowBuffer(buf, dst, pos, need)
				pos = 0
			}
		}

		pos += putString(dst[pos:], key)
		if item >= 0 {
			pos += putUint64(dst[pos:], uint64(item))
		} else {
			pos += putNegativeInt64(dst[pos:], item)
		}
	}
	_, _ = buf.Write(dst[:pos])
	return nil
}

func (w *Writer) encodeBufferMapStringUint64(value map[string]uint64) (err error) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x80)
		return nil
	}

	var (
		count     = uint32(len(value))
		headerLen = mapHeaderLen(count)
		initial   = len(value)
	)

	if initial > batchMapGrowElems {
		initial = batchMapGrowElems
	}

	if buf.Available() < headerLen+initial*2 {
		buf.Grow(headerLen + initial*16)
	}

	var (
		dst = buf.AvailableBuffer()
		pos = putMapHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for key, item := range value {
		var keyLen = len(key)
		if uint64(keyLen) > math.MaxUint32 {
			_, _ = buf.Write(dst[:pos])
			return ErrOverflow
		}

		if keyLen > math.MaxInt-14 {
			_, _ = buf.Write(dst[:pos])
			w.writeBufferString(key)
			var n = putUint64(w.state.scratch[:9], item)
			_, _ = buf.Write(w.state.scratch[:n])
			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			pos = 0
			continue
		}

		var need = 14 + keyLen
		if need > len(dst)-pos {
			need = stringHeaderLen(keyLen) + keyLen + uint64WireLen(item)
			if need > len(dst)-pos {
				dst = flushAndGrowBuffer(buf, dst, pos, need)
				pos = 0
			}
		}

		pos += putString(dst[pos:], key)
		pos += putUint64(dst[pos:], item)
	}
	_, _ = buf.Write(dst[:pos])
	return nil
}

func (w *Writer) encodeBufferMapStringFloat64(value map[string]float64) (err error) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x80)
		return nil
	}

	var (
		count     = uint32(len(value))
		headerLen = mapHeaderLen(count)
		initial   = len(value)
	)

	if initial > batchMapGrowElems {
		initial = batchMapGrowElems
	}

	if buf.Available() < headerLen+initial*10 {
		buf.Grow(headerLen + initial*20)
	}

	var (
		dst = buf.AvailableBuffer()
		pos = putMapHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for key, item := range value {
		var keyLen = len(key)
		if uint64(keyLen) > math.MaxUint32 {
			_, _ = buf.Write(dst[:pos])
			return ErrOverflow
		}

		if keyLen > math.MaxInt-14 {
			_, _ = buf.Write(dst[:pos])
			w.writeBufferString(key)
			_ = putFloat64(w.state.scratch[:9], item)
			_, _ = buf.Write(w.state.scratch[:9])
			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			pos = 0
			continue
		}

		var need = 14 + keyLen
		if need > len(dst)-pos {
			need = stringHeaderLen(keyLen) + keyLen + 9
			if need > len(dst)-pos {
				dst = flushAndGrowBuffer(buf, dst, pos, need)
				pos = 0
			}
		}

		pos += putString(dst[pos:], key)
		pos += putFloat64(dst[pos:], item)
	}
	_, _ = buf.Write(dst[:pos])
	return nil
}

func (w *Writer) encodeBufferMapStringBool(value map[string]bool) (err error) {
	var buf = w.state.bufferWriter
	if len(value) == 0 {
		_ = buf.WriteByte(0x80)
		return nil
	}

	var (
		count     = uint32(len(value))
		headerLen = mapHeaderLen(count)
		initial   = len(value)
	)

	if initial > batchMapGrowElems {
		initial = batchMapGrowElems
	}

	if buf.Available() < headerLen+initial*2 {
		buf.Grow(headerLen + initial*12)
	}

	var (
		dst = buf.AvailableBuffer()
		pos = putMapHeader(dst[:headerLen], count)
	)

	dst = dst[:cap(dst)]
	for key, item := range value {
		var keyLen = len(key)
		if uint64(keyLen) > math.MaxUint32 {
			_, _ = buf.Write(dst[:pos])
			return ErrOverflow
		}

		if keyLen > math.MaxInt-6 {
			_, _ = buf.Write(dst[:pos])
			w.writeBufferString(key)
			var tag byte = 0xc2
			if item {
				tag = 0xc3
			}

			_ = buf.WriteByte(tag)
			dst = buf.AvailableBuffer()
			dst = dst[:cap(dst)]
			pos = 0
			continue
		}

		var need = 6 + keyLen
		if need > len(dst)-pos {
			need = stringHeaderLen(keyLen) + keyLen + 1
			if need > len(dst)-pos {
				dst = flushAndGrowBuffer(buf, dst, pos, need)
				pos = 0
			}
		}

		pos += putString(dst[pos:], key)
		var tag byte = 0xc2
		if item {
			tag = 0xc3
		}

		dst[pos] = tag
		pos++
	}
	_, _ = buf.Write(dst[:pos])
	return nil
}
