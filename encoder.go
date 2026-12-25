package messagepack

import (
	"bytes"
	"fmt"
	"io"
	"reflect"
)

// NewEncoder attaches an Encoder to w without taking ownership or buffering output.
// A nil interface leaves the Encoder unattached.
func NewEncoder(w io.Writer) (out *Encoder) {
	var e Encoder
	e.reflected.writer.resetWithState(&e.writerState, w)
	return &e
}

// Encoder writes Go values to a caller-owned writer, preferring Encodee hooks.
// Reflection encoding reuses instance-owned scratch and cached per-type handlers.
// Its zero value is unattached. Encoding failures are terminal;
// instances must not be copied after first use or used concurrently.
type Encoder struct {
	reflected   reflectedEncoder
	writerState writerState
	stage       *bytes.Buffer
	closed      bool
}

// Encode uses Encodee when available and otherwise reflects supported Go values.
// Unsupported root kinds return ErrUnsupportedType without output or a terminal failure.
// Failures during encoding may leave partial output and prevent further encoding.
func (e *Encoder) Encode(value any) (err error) {
	if e.closed {
		return ErrClosed
	}

	if err = e.reflected.writer.ready(); err != nil {
		return err
	}

	var (
		s     = e.reflected.writer.state
		stage *bytes.Buffer
	)

	if s.bufferWriter == nil {
		stage = e.stage
		if stage == nil {
			stage = bytes.NewBuffer(make([]byte, 0, stageInitialSize))
			e.stage = stage
		} else {
			stage.Reset()
		}

		s.bufferWriter = stage
	}

	var (
		encodee Encodee
		ok      bool
	)

	if encodee, ok = value.(Encodee); ok {
		err = encodee.EncodeMessagePack(e.reflected.writer)
	} else {
		var handled bool
		if handled, err = e.reflected.encodeConcrete(value); !handled {
			var reflected = reflect.ValueOf(value)

			e.reflected.nonAddressable = false
			if reflected.IsValid() {
				var plan = e.reflected.lastPlan
				if plan != nil && reflected.Type() == e.reflected.lastType && plan.encodeKind == planKindPointer && !reflected.IsNil() {
					var elem = plan.element
					if elem != nil && elem.initialized.Load() && elem.encodeKind == planKindStruct {
						err = e.reflected.encodeStructBuffer(s.bufferWriter, elem, reflected.Elem(), 1)
					} else {
						err = e.reflected.encodePlanned(reflected, plan, 0)
					}
				} else if !supportsReflection(reflected.Kind()) {
					if stage != nil && s.bufferWriter == stage {
						s.bufferWriter = nil
					}

					return ErrUnsupportedType
				} else {
					err = e.reflected.encode(reflected, 0)
				}
			} else {
				err = e.reflected.encode(reflected, 0)
			}
		}
	}

	if stage != nil && s.bufferWriter == stage {
		s.bufferWriter = nil
		if stage.Len() > 0 {
			var (
				savedErr = s.err
				data     = stage.Bytes()
			)

			if len(data) <= payloadBufferSize {
				var (
					n    int
					wErr error
				)

				n, wErr = s.writer.Write(data)
				if wErr != nil || n != len(data) {
					if savedErr == nil {
						if wErr == nil {
							wErr = io.ErrShortWrite
						}

						_ = e.reflected.writer.destinationError("encode value", wErr)
					}
				}
			} else if flushErr := e.reflected.writer.writeStagedBytes("encode value", data); flushErr != nil && savedErr != nil {
				s.err = savedErr
			}

			stage.Reset()
		}
	}

	if s.err != nil {
		return s.err
	}

	if err != nil {
		s.err = fmt.Errorf("messagepack: encode value: %w", err)
		return s.err
	}

	return nil
}

// Close releases the output and internal scratch without flushing or closing the output.
// It prevents further encoding; repeated calls return the stored encoding failure, if any.
func (e *Encoder) Close() (err error) {
	e.closed = true
	e.reflected.lastType = nil
	e.reflected.lastPlan = nil
	e.stage = nil
	if e.reflected.writer.state == nil {
		return nil
	}

	var s = e.reflected.writer.state
	s.writer = nil
	s.bufferWriter = nil
	s.buffer = nil
	return s.err
}
