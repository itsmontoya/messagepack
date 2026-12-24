package messagepack

import (
	"errors"
	"fmt"
	"io"
	"reflect"
)

// NewDecoder attaches a Decoder to r without read-ahead or taking ownership.
// A nil interface leaves the Decoder unattached.
func NewDecoder(r io.Reader) (out *Decoder) {
	var d Decoder
	d.reflected.reader.resetWithState(&d.readerState, r)
	return &d
}

// Decoder reads Go values from a caller-owned reader, preferring Decodee hooks.
// Reflection decoding reuses instance-owned traversal state and cached type handlers.
// Its zero value is unattached. Decoding failures are terminal;
// instances must not be copied after first use or used concurrently.
type Decoder struct {
	reflected   reflectedDecoder
	readerState readerState
	closed      bool
}

// Decode uses Decodee when available and otherwise reflects a non-nil pointer target.
// Invalid targets and unsupported root kinds return ErrUnsupportedType before input.
// Failures during decoding may consume partial input and prevent further decoding.
// Returned hook errors preserve schema context; ignored Reader failures still surface.
// Reflected byte slices reuse capacity; reads may overwrite retained aliases even on failure.
func (d *Decoder) Decode(value any) (err error) {
	if d.closed {
		return ErrClosed
	}

	if err = d.reflected.reader.ready(); err != nil {
		return err
	}

	if decodee, ok := value.(Decodee); ok {
		err = decodee.DecodeMessagePack(d.reflected.reader)
	} else {
		var supported bool
		if supported, err = d.decodeValue(value); !supported {
			return ErrUnsupportedType
		}
	}

	var state = d.reflected.reader.state
	if err == nil {
		return state.err
	}

	if err == state.err {
		return err
	}

	state.err = fmt.Errorf("messagepack: decode value: %w", err)
	return state.err
}

func (d *Decoder) decodeValue(value any) (supported bool, err error) {
	var handled bool
	handled, supported, err = d.reflected.decodeConcrete(value)
	if !supported {
		return false, ErrUnsupportedType
	}

	if !handled {
		var target = reflect.ValueOf(value)
		if !target.IsValid() || target.Kind() != reflect.Pointer || target.IsNil() {
			return false, ErrUnsupportedType
		}

		target = target.Elem()
		if !supportsReflection(target.Kind()) {
			return false, ErrUnsupportedType
		}

		d.reflected.remainingVisits = maximumReflectionVisits
		d.reflected.started = false
		err = d.reflected.decode(target, 0)
	}

	var state = d.reflected.reader.state
	if err == nil {
		err = state.err
	}

	if d.reflected.started && err == state.err && errors.Is(err, io.EOF) {
		return true, d.reflected.reader.fail(fmt.Errorf("messagepack: decode reflected value: %w", io.ErrUnexpectedEOF))
	}

	return true, err
}

// Close releases the input and internal scratch without draining or closing the input.
// It prevents further decoding; repeated calls return the stored decoding failure, if any.
func (d *Decoder) Close() (err error) {
	d.closed = true
	d.reflected.lastType = nil
	d.reflected.lastPlan = nil
	if d.reflected.reader.state == nil {
		return nil
	}

	var s = d.reflected.reader.state
	s.reader = nil
	s.kind = readerKindGeneric
	s.buffer = nil
	return s.err
}
