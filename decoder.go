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

	var (
		decodee Decodee
		ok      bool
	)

	if decodee, ok = value.(Decodee); ok {
		err = decodee.DecodeMessagePack(d.reflected.reader)
	} else {
		var (
			handled   bool
			supported bool
		)

		handled, supported, err = d.reflected.decodeConcrete(value)
		if !supported {
			return ErrUnsupportedType
		}

		if !handled {
			var reflected = reflect.ValueOf(value)

			if !reflected.IsValid() || reflected.Kind() != reflect.Pointer || reflected.IsNil() {
				return ErrUnsupportedType
			}

			var (
				elem = reflected.Elem()
				plan = d.reflected.lastPlan
			)

			if plan != nil && elem.Type() == d.reflected.lastType && plan.initialized.Load() && plan.decodeKind == planKindStruct {
				d.reflected.remainingVisits = maximumReflectionVisits - 1
				d.reflected.started = false
				err = d.reflected.decodeStruct(elem, plan.fields, plan.fieldsByName, 0)
			} else {
				if !supportsReflection(elem.Kind()) {
					return ErrUnsupportedType
				}

				d.reflected.remainingVisits = maximumReflectionVisits
				d.reflected.started = false
				err = d.reflected.decode(elem, 0)
			}
		}

		if err == nil {
			err = d.reflected.reader.state.err
		}

		if d.reflected.started && err == d.reflected.reader.state.err && errors.Is(err, io.EOF) {
			err = d.reflected.reader.fail(fmt.Errorf("messagepack: decode reflected value: %w", io.ErrUnexpectedEOF))
		}
	}

	if err == nil {
		return d.reflected.reader.state.err
	}

	if err == d.reflected.reader.state.err {
		return err
	}

	d.reflected.reader.state.err = fmt.Errorf("messagepack: decode value: %w", err)
	return d.reflected.reader.state.err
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
