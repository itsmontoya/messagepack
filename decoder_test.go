package messagepack

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestDecoderDecodee(t *testing.T) {
	var (
		fixture = applicationMessageFixture()
		input   = &decoderTestReader{data: bytes.Repeat(fixture, 2), maxRead: 1}
		d       = NewDecoder(input)
		message applicationMessage
		want    = applicationMessage{ID: 7, Name: "Ada", Active: true, Score: 1.5,
			Payload: []byte{1, 2}, Samples: [2]int64{-1, 2}}
		err error
	)

	for count := 1; count <= 2; count++ {
		if err = d.Decode(&message); err != nil {
			t.Fatal(err)
		}

		if !reflect.DeepEqual(message, want) || input.position != count*len(fixture) {
			t.Fatalf("Decode call %d = %+v, position %d", count, message, input.position)
		}
	}
	if input.closes != 0 {
		t.Fatal("Decode closed its input")
	}
}

func TestDecoderUnsupportedValues(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{name: "nil"},
		{name: "bool value", value: true},
		{name: "integer value", value: int64(42)},
		{name: "string value", value: "id"},
		{name: "bytes value", value: []byte{1, 2}},
		{name: "nil pointer", value: (*bool)(nil)},
		{name: "channel", value: new(chan int)},
		{name: "function", value: new(func())},
		{name: "complex", value: new(complex64)},
		{name: "map", value: map[string]int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				input = &decoderTestReader{data: []byte{0xc3}}
				d     = NewDecoder(input)
				value = &decoderTestDecodee{decode: func(r Reader) (err error) {
					_, err = r.DecodeBool()
					return err
				}}
				err = d.Decode(tt.value)
			)

			if err != ErrUnsupportedType || input.reads != 0 {
				t.Fatalf("Decode(%T) = %v, reads %d", tt.value, err, input.reads)
			}

			if err = d.Decode(value); err != nil || value.calls != 1 || input.position != 1 {
				t.Fatalf("Decode after unsupported target = %v, calls %d, position %d", err, value.calls, input.position)
			}
		})
	}
}

func TestDecoderTypedNilDecodee(t *testing.T) {
	var value *decoderTestDecodee
	if err := NewDecoder(bytes.NewReader([]byte{0xc0})).Decode(value); err != nil {
		t.Fatal(err)
	}
}

func TestDecoderReflection(t *testing.T) {
	type identifier uint16
	type octet byte
	tests := []struct {
		name string
		wire []byte
		want any
	}{
		{name: "bool", wire: []byte{0xc3}, want: true},
		{name: "int", wire: []byte{0xff}, want: int(-1)},
		{name: "int8", wire: []byte{0xff}, want: int8(-1)},
		{name: "int16", wire: []byte{0xff}, want: int16(-1)},
		{name: "int32", wire: []byte{0xff}, want: int32(-1)},
		{name: "int64", wire: []byte{0xff}, want: int64(-1)},
		{name: "uint", wire: []byte{42}, want: uint(42)},
		{name: "uint8", wire: []byte{42}, want: uint8(42)},
		{name: "uint16", wire: []byte{42}, want: uint16(42)},
		{name: "uint32", wire: []byte{42}, want: uint32(42)},
		{name: "uint64", wire: []byte{42}, want: uint64(42)},
		{name: "uintptr", wire: []byte{42}, want: uintptr(42)},
		{name: "named integer", wire: []byte{42}, want: identifier(42)},
		{name: "float32", wire: []byte{0xca, 0x3f, 0xc0, 0, 0}, want: float32(1.5)},
		{name: "float64", wire: []byte{0xcb, 0x3f, 0xf8, 0, 0, 0, 0, 0, 0}, want: 1.5},
		{name: "widen float32", wire: []byte{0xca, 0x3f, 0xc0, 0, 0}, want: 1.5},
		{name: "string", wire: []byte{0xa2, 'i', 'd'}, want: "id"},
		{name: "bytes", wire: []byte{0xc4, 2, 1, 2}, want: []byte{1, 2}},
		{name: "named bytes", wire: []byte{0xc4, 2, 1, 2}, want: []octet{1, 2}},
		{name: "empty bytes", wire: []byte{0xc4, 0}, want: []byte{}},
		{name: "nil bytes", wire: []byte{0xc0}, want: []byte(nil)},
		{name: "array", wire: []byte{0x92, 1, 0xff}, want: [2]int{1, -1}},
		{name: "slice", wire: []byte{0x92, 1, 0xff}, want: []int{1, -1}},
		{name: "nil slice", wire: []byte{0xc0}, want: []int(nil)},
		{name: "empty slice", wire: []byte{0x90}, want: []int{}},
		{name: "map", wire: []byte{0x81, 0xa2, 'i', 'd', 42}, want: map[string]int{"id": 42}},
		{name: "nil map", wire: []byte{0xc0}, want: map[string]int(nil)},
		{name: "empty map", wire: []byte{0x80}, want: map[string]int{}},
		{name: "struct", wire: []byte{0x81, 0xa2, 'I', 'D', 42}, want: struct{ ID int }{ID: 42}},
		{name: "nested", wire: []byte{0x91, 0x81, 0xa2, 'o', 'k', 0x91, 0xc3}, want: []map[string][]bool{{"ok": {true}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				input  = &decoderTestReader{data: append(append([]byte{}, tt.wire...), 0xc3), maxRead: 1, endErr: io.EOF}
				d      = NewDecoder(input)
				target = reflect.New(reflect.TypeOf(tt.want))
				tail   bool
				err    = d.Decode(target.Interface())
			)

			if err != nil || !reflect.DeepEqual(target.Elem().Interface(), tt.want) || input.position != len(tt.wire) {
				t.Fatalf("Decode = (%#v, %v), position %d, want %#v", target.Elem().Interface(), err, input.position, tt.want)
			}

			if err = d.Decode(&tail); err != nil || !tail || input.position != len(input.data) {
				t.Fatalf("Decode next = (%v, %v), position %d", tail, err, input.position)
			}
		})
	}
}

func TestDecoderReflectionBytesReuse(t *testing.T) {
	tests := []struct {
		name       string
		length     int
		capacity   int
		nilInitial bool
		wire       []byte
		want       []byte
		reuse      bool
	}{
		{name: "grow nil", nilInitial: true, wire: []byte{0xc4, 2, 1, 2}, want: []byte{1, 2}},
		{name: "grow small", length: 1, capacity: 1, wire: []byte{0xc4, 2, 1, 2}, want: []byte{1, 2}},
		{name: "same length", length: 2, capacity: 2, wire: []byte{0xc4, 2, 1, 2}, want: []byte{1, 2}, reuse: true},
		{name: "extend length", length: 1, capacity: 8, wire: []byte{0xc4, 2, 1, 2}, want: []byte{1, 2}, reuse: true},
		{name: "shorten length", length: 4, capacity: 8, wire: []byte{0xc4, 2, 1, 2}, want: []byte{1, 2}, reuse: true},
		{name: "zero length capacity", capacity: 8, wire: []byte{0xc4, 2, 1, 2}, want: []byte{1, 2}, reuse: true},
		{name: "empty binary retains capacity", length: 4, capacity: 8, wire: []byte{0xc4, 0}, want: []byte{}, reuse: true},
		{name: "empty binary from nil", nilInitial: true, wire: []byte{0xc4, 0}, want: []byte{}},
		{name: "nil clears capacity", length: 4, capacity: 8, wire: []byte{0xc0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var initial = make([]byte, tt.length, tt.capacity)
			if tt.nilInitial {
				initial = nil
			}

			var storage = initial[:cap(initial)]
			for index := range storage {
				storage[index] = 9
			}
			var (
				before = append([]byte(nil), storage...)
				value  = struct{ Payload []byte }{Payload: initial}
				wire   = append([]byte{0x81, 0xa7, 'P', 'a', 'y', 'l', 'o', 'a', 'd'}, tt.wire...)
				input  = &decoderTestReader{data: append(wire, 0xc3), maxRead: 1, endErr: io.EOF}
				d      = NewDecoder(input)
				tail   bool
				err    = d.Decode(&value)
			)

			if err != nil || !reflect.DeepEqual(value.Payload, tt.want) || input.position != len(wire) {
				t.Fatalf("Decode = (%x, %v), position %d, want %x", value.Payload, err, input.position, tt.want)
			}

			if tt.reuse {
				if cap(value.Payload) != cap(initial) || &value.Payload[:cap(value.Payload)][0] != &storage[0] {
					t.Fatal("Decode replaced sufficient destination capacity")
				}

				copy(before, tt.want)
			} else if len(value.Payload) > 0 && len(storage) > 0 && &value.Payload[0] == &storage[0] {
				t.Fatal("Decode reused insufficient capacity")
			}

			if !bytes.Equal(storage, before) {
				t.Fatalf("original backing array = %x, want %x", storage, before)
			}

			if tt.want == nil && cap(value.Payload) != 0 {
				t.Fatal("wire nil retained destination capacity")
			}

			if err = d.Decode(&tail); err != nil || !tail {
				t.Fatalf("Decode next = (%v, %v)", tail, err)
			}
		})
	}
}

func TestDecoderReflectionNamedBytesReuse(t *testing.T) {
	type octet byte
	type payload []octet
	var (
		value   = make(payload, 1, 8)
		backing = &value[0]
		err     = NewDecoder(bytes.NewReader([]byte{0xc4, 2, 1, 2})).Decode(&value)
	)

	if err != nil || !reflect.DeepEqual(value, payload{1, 2}) || cap(value) != 8 || &value[0] != backing {
		t.Fatalf("Decode named bytes = (%v, %v), capacity %d", value, err, cap(value))
	}
}

func TestDecoderReflectionBytesReuseAliases(t *testing.T) {
	var (
		firstWire = []byte{0x81, 0xa7, 'P', 'a', 'y', 'l', 'o', 'a', 'd', 0xc4, 2, 1, 2}
		wire      = append(append([]byte(nil), firstWire...), firstWire...)
		value     = struct{ Payload []byte }{Payload: make([]byte, 0, 8)}
		d         = NewDecoder(bytes.NewReader(wire))
		err       error
	)

	wire[len(wire)-2], wire[len(wire)-1] = 3, 4
	if err = d.Decode(&value); err != nil {
		t.Fatal(err)
	}

	var alias = value.Payload
	wire[len(firstWire)-2], wire[len(firstWire)-1] = 0, 0
	if !bytes.Equal(alias, []byte{1, 2}) {
		t.Fatal("decoded bytes alias input storage")
	}

	if err = d.Decode(&value); err != nil || !bytes.Equal(value.Payload, []byte{3, 4}) || !bytes.Equal(alias, value.Payload) {
		t.Fatalf("repeated Decode = (%x, %v), retained alias %x", value.Payload, err, alias)
	}

	if &value.Payload[0] != &alias[0] {
		t.Fatal("repeated Decode replaced destination storage")
	}
}

func TestDecoderReflectionBytesReuseFailures(t *testing.T) {
	var (
		sourceFailure = errors.New("test: reused bytes source failure")
		tests         = []struct {
			name    string
			wire    []byte
			limit   uint64
			endErr  error
			wantErr error
			changed []byte
		}{
			{name: "limit before writes", wire: []byte{0xc4, 4, 1, 2, 3, 4}, limit: 3, wantErr: ErrLimitExceeded},
			{name: "wrong family", wire: []byte{0xa0}, wantErr: ErrTypeMismatch},
			{name: "truncated header", wire: []byte{0xc5, 0}, wantErr: io.ErrUnexpectedEOF},
			{name: "truncated reused body", wire: []byte{0xc4, 4, 1, 2}, wantErr: io.ErrUnexpectedEOF, changed: []byte{1, 2}},
			{name: "truncated grown body", wire: []byte{0xc4, 9, 1, 2}, wantErr: io.ErrUnexpectedEOF},
			{name: "source failure", wire: []byte{0xc4, 4, 1, 2, 3, 4}, endErr: sourceFailure, wantErr: sourceFailure, changed: []byte{1, 2, 3, 4}},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				storage = bytes.Repeat([]byte{9}, 8)
				value   = storage[:3]
				input   = &decoderTestReader{data: tt.wire, maxRead: 1, endErr: tt.endErr}
				d       = NewDecoder(input)
				err     error
			)

			if err = d.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: tt.limit}); err != nil {
				t.Fatal(err)
			}

			var (
				first = d.Decode(&value)
				reads = input.reads
				want  = bytes.Repeat([]byte{9}, 8)
			)

			copy(want, tt.changed)
			if !errors.Is(first, tt.wantErr) || len(value) != 3 || cap(value) != 8 || &value[0] != &storage[0] {
				t.Fatalf("Decode = (%x, %v), capacity %d, want %v without replacing the slice", value, first, cap(value), tt.wantErr)
			}

			if !bytes.Equal(storage, want) {
				t.Fatalf("backing array after failure = %x, want %x", storage, want)
			}

			if err = d.Decode(&value); err != first || input.reads != reads {
				t.Fatalf("terminal Decode = %v, reads %d, want (%v, %d)", err, input.reads, first, reads)
			}
		})
	}
}

func TestDecoderReflectionBytesReuseAllocations(t *testing.T) {
	for _, size := range []int{2, 1024, 65536} {
		t.Run(fmt.Sprintf("Bytes%d", size), func(t *testing.T) {
			var (
				value  = struct{ Payload []byte }{Payload: bytes.Repeat([]byte{7}, size)}
				output bytes.Buffer
				err    error
			)

			if err = NewEncoder(&output).Encode(&value); err != nil {
				t.Fatal(err)
			}

			var (
				input = bytes.NewReader(output.Bytes())
				d     = NewDecoder(input)
			)

			if err = d.Decode(&value); err != nil {
				t.Fatal(err)
			}

			var allocs = testing.AllocsPerRun(100, func() {
				input.Reset(output.Bytes())
				err = d.Decode(&value)
			})
			if err != nil || allocs != 0 {
				t.Fatalf("reused bytes Decode = %v, %.0f allocations, want zero", err, allocs)
			}

			if len(value.Payload) != size || value.Payload[0] != 7 || value.Payload[size-1] != 7 || input.Len() != 0 {
				t.Fatalf("reused payload length %d, remaining %d", len(value.Payload), input.Len())
			}
		})
	}
}

func TestDecoderReflectionInterface(t *testing.T) {
	tests := []struct {
		name string
		wire []byte
		want any
	}{
		{name: "nil", wire: []byte{0xc0}},
		{name: "bool", wire: []byte{0xc3}, want: true},
		{name: "unsigned", wire: []byte{42}, want: uint64(42)},
		{name: "signed", wire: []byte{0xff}, want: int64(-1)},
		{name: "positive signed", wire: []byte{0xd0, 42}, want: int64(42)},
		{name: "maximum unsigned", wire: []byte{0xcf, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, want: uint64(math.MaxUint64)},
		{name: "float32", wire: []byte{0xca, 0x3f, 0xc0, 0, 0}, want: float32(1.5)},
		{name: "float64", wire: []byte{0xcb, 0x3f, 0xf8, 0, 0, 0, 0, 0, 0}, want: 1.5},
		{name: "string", wire: []byte{0xa2, 'i', 'd'}, want: "id"},
		{name: "binary", wire: []byte{0xc4, 2, 1, 2}, want: []byte{1, 2}},
		{name: "array", wire: []byte{0x92, 1, 0xff}, want: []any{uint64(1), int64(-1)}},
		{name: "map", wire: []byte{0x81, 0xa2, 'i', 'd', 42}, want: map[any]any{"id": uint64(42)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				value any
				err   = NewDecoder(bytes.NewReader(tt.wire)).Decode(&value)
			)

			if err != nil || !reflect.DeepEqual(value, tt.want) {
				t.Fatalf("Decode interface = (%#v, %v), want %#v", value, err, tt.want)
			}
		})
	}
}

func TestDecoderReflectionPointers(t *testing.T) {
	var (
		value **int
		d     = NewDecoder(bytes.NewReader([]byte{42, 0xc0}))
		err   = d.Decode(&value)
	)

	if err != nil || value == nil || *value == nil || **value != 42 {
		t.Fatalf("Decode pointer chain = (%v, %v)", value, err)
	}

	if err = d.Decode(&value); err != nil || value != nil {
		t.Fatalf("Decode nil pointer = (%v, %v)", value, err)
	}
}

func TestDecoderReflectionStructFields(t *testing.T) {
	var (
		value = struct {
			hidden int
			ID     int
		}{ID: 1, hidden: 9}
		wire = []byte{0x84, 0xa2, 'I', 'D', 2, 0xa1, 'x', 0x91, 0x81, 0xa1, 'y', 0xc3,
			0xa6, 'h', 'i', 'd', 'd', 'e', 'n', 0, 0xa2, 'I', 'D', 42, 0xc3}
		input = bytes.NewReader(wire)
		d     = NewDecoder(input)
		err   = d.Decode(&value)
	)

	if err != nil || value.ID != 42 || value.hidden != 9 || input.Len() != 1 {
		t.Fatalf("Decode struct = (%+v, %v), remaining %d", value, err, input.Len())
	}
}

func TestDecoderReflectionNestedHook(t *testing.T) {
	var (
		value = struct{ Value *decoderTestDecodee }{
			Value: &decoderTestDecodee{decode: func(r Reader) (err error) { return r.Skip() }},
		}
		wire = []byte{0x81, 0xa5, 'V', 'a', 'l', 'u', 'e', 0x91, 42}
		err  = NewDecoder(bytes.NewReader(wire)).Decode(&value)
	)

	if err != nil || value.Value.calls != 1 {
		t.Fatalf("Decode nested hook = %v, calls %d", err, value.Value.calls)
	}
}

func TestDecoderReflectionCachedInterfaceHooks(t *testing.T) {
	var (
		hook      = &decoderTestDecodee{decode: func(r Reader) (err error) { return r.Skip() }}
		value any = uint64(0)
		d         = NewDecoder(bytes.NewReader([]byte{42, 0x91, 1, 0xc0}))
		err   error
	)

	if err = d.Decode(&value); err != nil || value != uint64(42) {
		t.Fatalf("Decode scalar interface = (%v, %v)", value, err)
	}

	value = hook
	if err = d.Decode(&value); err != nil || hook.calls != 1 || value != hook {
		t.Fatalf("Decode cached interface hook = (%v, %v), calls %d", value, err, hook.calls)
	}

	value = (*decoderTestDecodee)(nil)
	if err = d.Decode(&value); err != nil || value != (*decoderTestDecodee)(nil) {
		t.Fatalf("Decode cached typed nil interface hook = (%v, %v)", value, err)
	}
}

func TestDecoderReflectionWarmedAllocations(t *testing.T) {
	var (
		value = struct {
			ID     uint64
			Count  int64
			Active bool
			Ratio  float64
		}{ID: 42, Count: -3, Active: true, Ratio: 1.5}
		output bytes.Buffer
		err    error
	)

	if err = NewEncoder(&output).Encode(&value); err != nil {
		t.Fatal(err)
	}

	var (
		input = bytes.NewReader(output.Bytes())
		d     = NewDecoder(input)
	)

	if err = d.Decode(&value); err != nil {
		t.Fatal(err)
	}

	var allocs = testing.AllocsPerRun(100, func() {
		input.Reset(output.Bytes())
		err = d.Decode(&value)
	})
	if err != nil || allocs != 0 {
		t.Fatalf("warmed struct Decode = %v, %.0f allocations, want zero", err, allocs)
	}

	if value.ID != 42 || value.Count != -3 || !value.Active || value.Ratio != 1.5 || input.Len() != 0 {
		t.Fatalf("warmed struct Decode = %+v, remaining %d", value, input.Len())
	}
}

func TestDecoderReflectionWarmedStringAllocations(t *testing.T) {
	for _, length := range []int{3, 10, 1024, payloadBufferSize} {
		t.Run(fmt.Sprintf("Bytes%d", length), func(t *testing.T) {
			var (
				want   = strings.Repeat("x", length)
				value  = struct{ Name string }{Name: want}
				output bytes.Buffer
				err    error
			)

			if err = NewEncoder(&output).Encode(&value); err != nil {
				t.Fatal(err)
			}

			var (
				input  = bytes.NewReader(output.Bytes())
				d      = NewDecoder(input)
				allocs = testing.AllocsPerRun(100, func() {
					input.Reset(output.Bytes())
					err = d.Decode(&value)
				})
			)

			if err != nil || allocs > 1 || value.Name != want || input.Len() != 0 {
				t.Fatalf("warmed string Decode = %v, %g allocations, remaining %d", err, allocs, input.Len())
			}
		})
	}
}

func TestDecoderReflectionVisitBudgetPerRoot(t *testing.T) {
	var (
		value  [maximumReflectionVisits - 1]bool
		output bytes.Buffer
		writer = NewWriter(&output)
		err    error
	)

	if err = writer.EncodeArrayHeader(uint32(len(value))); err != nil {
		t.Fatal(err)
	}

	var (
		wire  = append(output.Bytes(), bytes.Repeat([]byte{0xc3}, len(value))...)
		input = bytes.NewReader(bytes.Repeat(wire, 2))
		d     = NewDecoder(input)
	)

	for index := 0; index < 2; index++ {
		if err = d.Decode(&value); err != nil || !value[0] || !value[len(value)-1] {
			t.Fatalf("Decode root %d = %v", index, err)
		}
	}
	if err = d.Decode(&value); !errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Decode after complete roots = %v, want clean EOF", err)
	}
}

func TestDecoderReflectionAllocatesHookPointer(t *testing.T) {
	var (
		value   **applicationMessage
		fixture = applicationMessageFixture()
		input   = bytes.NewReader(fixture)
		err     = NewDecoder(input).Decode(&value)
	)

	if err != nil || value == nil || *value == nil || (**value).ID != 7 || input.Len() != 0 {
		t.Fatalf("Decode pointer hook = (%v, %v), remaining %d", value, err, input.Len())
	}
}

func TestDecoderReflectionSourceFailure(t *testing.T) {
	var (
		sourceFailure = errors.New("test: reflection source failure")
		input         = &decoderTestReader{data: []byte{0xc3}, endErr: sourceFailure}
		d             = NewDecoder(input)
		value         bool
		first         = d.Decode(&value)
		reads         = input.reads
		err           error
	)

	if !errors.Is(first, sourceFailure) || first == sourceFailure || value {
		t.Fatalf("Decode = (%v, %v), want wrapped source failure", value, first)
	}

	if err = d.Decode(&value); err != first || input.reads != reads {
		t.Fatalf("terminal Decode = %v, reads %d", err, input.reads)
	}
}

func TestDecoderReflectionIgnoredHookEOF(t *testing.T) {
	var (
		value = struct{ Value decoderTestDecodee }{
			Value: decoderTestDecodee{decode: func(r Reader) (err error) {
				_ = r.DecodeNil()
				return nil
			}},
		}
		wire = []byte{0x81, 0xa5, 'V', 'a', 'l', 'u', 'e'}
		err  = NewDecoder(bytes.NewReader(wire)).Decode(&value)
	)

	if !errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) || value.Value.calls != 1 {
		t.Fatalf("Decode ignored child EOF = %v, calls %d", err, value.Value.calls)
	}
}

func TestDecoderReflectionFailuresAreTerminal(t *testing.T) {
	tests := []struct {
		name    string
		wire    []byte
		target  any
		wantErr error
	}{
		{name: "signed overflow", wire: []byte{0xcc, 128}, target: new(int8), wantErr: ErrOverflow},
		{name: "unsigned overflow", wire: []byte{0xcd, 1, 0}, target: new(uint8), wantErr: ErrOverflow},
		{name: "negative unsigned", wire: []byte{0xff}, target: new(uint64), wantErr: ErrOverflow},
		{name: "unsigned to signed overflow", wire: []byte{0xcf, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, target: new(int64), wantErr: ErrOverflow},
		{name: "float narrowing", wire: []byte{0xcb}, target: new(float32), wantErr: ErrTypeMismatch},
		{name: "family mismatch", wire: []byte{0xa0}, target: new(bool), wantErr: ErrTypeMismatch},
		{name: "array length", wire: []byte{0x92}, target: new([1]int), wantErr: ErrTypeMismatch},
		{name: "invalid map key", wire: []byte{0x81, 0x90}, target: new(any), wantErr: ErrTypeMismatch},
		{name: "reserved", wire: []byte{0xc1}, target: new(any), wantErr: ErrInvalidFormat},
		{name: "extension", wire: []byte{0xd4}, target: new(any), wantErr: ErrUnsupportedType},
		{name: "hostile slice count", wire: []byte{0xdd, 0xff, 0xff, 0xff, 0xff}, target: new([]int), wantErr: ErrLimitExceeded},
		{name: "hostile map count", wire: []byte{0xdf, 0xff, 0xff, 0xff, 0xff}, target: new(map[string]int), wantErr: ErrLimitExceeded},
		{name: "oversized payload", wire: []byte{0xc6, 1, 0, 0, 1}, target: new([]byte), wantErr: ErrLimitExceeded},
		{name: "missing array child", wire: []byte{0x91}, target: new([]int), wantErr: io.ErrUnexpectedEOF},
		{name: "missing map key", wire: []byte{0x81}, target: new(map[string]int), wantErr: io.ErrUnexpectedEOF},
		{name: "missing map value", wire: []byte{0x81, 0xa0}, target: new(map[string]int), wantErr: io.ErrUnexpectedEOF},
		{name: "truncated integer", wire: []byte{0xcd, 1}, target: new(int), wantErr: io.ErrUnexpectedEOF},
		{name: "empty input", target: new(int), wantErr: io.EOF},
		{name: "depth", wire: bytes.Repeat([]byte{0x91}, maximumReflectionDepth+1), target: new(any), wantErr: ErrLimitExceeded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				input = &decoderTestReader{data: tt.wire, maxRead: 1, endErr: io.EOF}
				d     = NewDecoder(input)
				first = d.Decode(tt.target)
				reads = input.reads
				tail  bool
				err   error
			)

			if !errors.Is(first, tt.wantErr) {
				t.Fatalf("Decode = %v, want %v", first, tt.wantErr)
			}

			if tt.wantErr == io.ErrUnexpectedEOF && errors.Is(first, io.EOF) {
				t.Fatal("incomplete reflected value matches clean EOF")
			}

			if tt.wantErr != io.EOF && tt.wantErr != io.ErrUnexpectedEOF && first != tt.wantErr {
				t.Fatalf("Decode wrapped codec sentinel %v", first)
			}

			if err = d.Decode(&tail); err != first || input.reads != reads {
				t.Fatalf("terminal Decode = %v, reads %d", err, input.reads)
			}

			if err = d.Close(); err != first {
				t.Fatalf("Close = %v, want %v", err, first)
			}
		})
	}
}

func TestDecoderReflectionFloat32Bits(t *testing.T) {
	var (
		value float32
		err   = NewDecoder(bytes.NewReader([]byte{0xca, 0x7f, 0x80, 0, 1})).Decode(&value)
	)

	if err != nil || math.Float32bits(value) != 0x7f800001 {
		t.Fatalf("Decode signaling NaN = (%x, %v)", math.Float32bits(value), err)
	}
}

func TestDecoderFailuresAreTerminal(t *testing.T) {
	var (
		customFailure = errors.New("test: custom decoding failure")
		sourceFailure = errors.New("test: source failure")
		tests         = []struct {
			name    string
			wire    []byte
			endErr  error
			decode  func(r Reader) (err error)
			wantErr error
		}{
			{name: "custom before input", wire: []byte{0x91}, wantErr: customFailure,
				decode: func(r Reader) (err error) { return customFailure }},
			{name: "custom after input", wire: []byte{0x91}, wantErr: customFailure,
				decode: func(r Reader) (err error) {
					if _, err = r.DecodeArrayHeader(); err != nil {
						return err
					}

					return customFailure
				}},
			{name: "source", endErr: sourceFailure, wantErr: sourceFailure,
				decode: func(r Reader) (err error) { return r.DecodeNil() }},
			{name: "empty input", wantErr: io.EOF,
				decode: func(r Reader) (err error) { return r.DecodeNil() }},
			{name: "truncated integer", wire: []byte{0xcd, 1}, wantErr: io.ErrUnexpectedEOF,
				decode: func(r Reader) (err error) { _, err = r.DecodeUint64(); return err }},
			{name: "classification", wire: []byte{0xc1}, wantErr: ErrInvalidFormat,
				decode: func(r Reader) (err error) { return r.DecodeNil() }},
			{name: "ignored read failure", endErr: sourceFailure, wantErr: sourceFailure,
				decode: func(r Reader) (err error) { _ = r.DecodeNil(); return nil }},
			{name: "schema error after read failure", endErr: sourceFailure, wantErr: customFailure,
				decode: func(r Reader) (err error) { _ = r.DecodeNil(); return customFailure }},
		}
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				input = &decoderTestReader{data: tt.wire, endErr: tt.endErr}
				d     = NewDecoder(input)
				value = &decoderTestDecodee{decode: tt.decode}
				first = d.Decode(value)
				reads = input.reads
				err   error
			)

			if !errors.Is(first, tt.wantErr) {
				t.Fatalf("Decode = %v, want %v", first, tt.wantErr)
			}

			if tt.wantErr == ErrInvalidFormat && first != tt.wantErr {
				t.Fatal("Reader classification sentinel was wrapped")
			}

			if err = d.Decode(value); err != first || value.calls != 1 || input.reads != reads {
				t.Fatalf("terminal Decode = %v, calls %d, reads %d", err, value.calls, input.reads)
			}

			for count := 0; count < 2; count++ {
				if err = d.Close(); err != first || input.closes != 0 || input.reads != reads {
					t.Fatalf("Close = %v, closes %d, reads %d", err, input.closes, input.reads)
				}
			}
		})
	}
}

func TestDecoderCloseLeavesInputOpen(t *testing.T) {
	var (
		input = &decoderTestReader{data: []byte{0xc0, 0xc3}}
		d     = NewDecoder(input)
		value *decoderTestDecodee
		err   = d.Decode(value)
		reads = input.reads
		tail  [1]byte
		n     int
	)

	if err != nil {
		t.Fatal(err)
	}

	for count := 0; count < 2; count++ {
		if err = d.Close(); err != nil || input.closes != 0 || input.reads != reads {
			t.Fatalf("Close = %v, closes %d, reads %d", err, input.closes, input.reads)
		}
	}
	if err = d.Decode(value); err != ErrClosed || input.reads != reads {
		t.Fatalf("Decode after Close = %v, reads %d", err, input.reads)
	}

	n, err = input.Read(tail[:])
	if err != nil || n != 1 || tail[0] != 0xc3 {
		t.Fatalf("input after Close = (%x, %d, %v)", tail, n, err)
	}
}

func TestDecoderUninitialized(t *testing.T) {
	for _, d := range []*Decoder{{}, NewDecoder(nil)} {
		var value *decoderTestDecodee
		if err := d.Decode(value); err != ErrUninitialized {
			t.Fatalf("unattached Decode = %v", err)
		}

		if err := d.Close(); err != nil {
			t.Fatal(err)
		}

		if err := d.Decode(value); err != ErrClosed {
			t.Fatalf("closed Decode = %v", err)
		}
	}
}

func TestDecoderConcreteContainers(t *testing.T) {
	type record struct {
		ID   uint64
		Name string
	}
	var (
		longStrings = make([]string, 80)
		longInt64s  = make([]int64, 80)
		longInts    = make([]int, 80)
		longUint64s = make([]uint64, 80)
		longFloats  = make([]float64, 80)
		longBools   = make([]bool, 80)
		longAnys    = make([]any, 80)
		longRecords = make([]record, 80)
		largeMap    = make(map[string]int64, 80)
	)

	for index := 0; index < 80; index++ {
		longStrings[index] = fmt.Sprintf("s-%02d", index)
		longInt64s[index] = int64(index) - 40
		longInts[index] = index - 40
		longUint64s[index] = uint64(index) * 3
		longFloats[index] = float64(index) * 0.5
		longBools[index] = index%2 == 0
		longAnys[index] = uint64(index)
		longRecords[index] = record{ID: uint64(index), Name: fmt.Sprintf("r-%02d", index)}
		largeMap[fmt.Sprintf("k-%02d", index)] = int64(index) * 7
	}
	tests := []struct {
		name  string
		value any
	}{
		{name: "nil []string", value: []string(nil)},
		{name: "empty []string", value: []string{}},
		{name: "long []string", value: longStrings},
		{name: "nil []int", value: []int(nil)},
		{name: "empty []int", value: []int{}},
		{name: "long []int", value: longInts},
		{name: "nil []int64", value: []int64(nil)},
		{name: "empty []int64", value: []int64{}},
		{name: "long []int64", value: longInt64s},
		{name: "nil []uint64", value: []uint64(nil)},
		{name: "empty []uint64", value: []uint64{}},
		{name: "long []uint64", value: longUint64s},
		{name: "nil []float64", value: []float64(nil)},
		{name: "empty []float64", value: []float64{}},
		{name: "long []float64", value: longFloats},
		{name: "nil []bool", value: []bool(nil)},
		{name: "empty []bool", value: []bool{}},
		{name: "long []bool", value: longBools},
		{name: "nil []any", value: []any(nil)},
		{name: "empty []any", value: []any{}},
		{name: "long []any", value: longAnys},
		{name: "long generic slice", value: longRecords},
		{name: "nil map[string]string", value: map[string]string(nil)},
		{name: "empty map[string]string", value: map[string]string{}},
		{name: "map[string]string", value: map[string]string{"a": "1", "b": "2"}},
		{name: "map[string]int", value: map[string]int{"a": -1, "b": 2}},
		{name: "nil map[string]int64", value: map[string]int64(nil)},
		{name: "empty map[string]int64", value: map[string]int64{}},
		{name: "large map[string]int64", value: largeMap},
		{name: "map[string]uint64", value: map[string]uint64{"a": 1, "b": 2}},
		{name: "map[string]float64", value: map[string]float64{"a": 1.5, "b": -2.5}},
		{name: "map[string]bool", value: map[string]bool{"a": true, "b": false}},
		{name: "nil map[string]any", value: map[string]any(nil)},
		{name: "empty map[string]any", value: map[string]any{}},
		{name: "map[string]any", value: map[string]any{"s": "ok", "u": uint64(7), "i": int64(-3), "b": true, "n": nil}},
		{name: "nil map[any]any", value: map[any]any(nil)},
		{name: "empty map[any]any", value: map[any]any{}},
		{name: "map[any]any", value: map[any]any{"k": uint64(9), uint64(1): "v"}},
		{name: "generic map bytes non-aliasing", value: map[string][]byte{"a": {1, 2, 3}, "b": {4, 5, 6}, "c": {7, 8, 9}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				output bytes.Buffer
				err    = NewEncoder(&output).Encode(tt.value)
			)

			if err != nil {
				t.Fatalf("Encode = %v", err)
			}

			var (
				input  = bytes.NewReader(output.Bytes())
				target = reflect.New(reflect.TypeOf(tt.value))
			)

			if err = NewDecoder(input).Decode(target.Interface()); err != nil {
				t.Fatalf("Decode = %v", err)
			}

			if !reflect.DeepEqual(target.Elem().Interface(), tt.value) || input.Len() != 0 {
				t.Fatalf("Decode = %#v, remaining %d, want %#v", target.Elem().Interface(), input.Len(), tt.value)
			}
		})
	}
}

func TestDecoderConcreteAdversarialAndErrors(t *testing.T) {
	t.Run("typed nil pointers", func(t *testing.T) {
		var targets = []any{
			(*[]string)(nil),
			(*[]int64)(nil),
			(*map[string]int64)(nil),
			(*map[string]any)(nil),
			(*any)(nil),
		}

		for _, target := range targets {
			var (
				input = &decoderTestReader{data: []byte{0xc0}}
				err   = NewDecoder(input).Decode(target)
			)

			if err != ErrUnsupportedType || input.reads != 0 {
				t.Fatalf("Decode(%T) = (%v, %d reads), want (ErrUnsupportedType, 0)", target, err, input.reads)
			}
		}
	})

	t.Run("truncated large declared slice count", func(t *testing.T) {
		var (
			wire  = []byte{0xdd, 0x00, 0x0f, 0x00, 0x00}
			items []int64
			err   = NewDecoder(bytes.NewReader(wire)).Decode(&items)
		)

		if !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("Decode truncated large slice = %v, want io.ErrUnexpectedEOF", err)
		}
	})

	t.Run("unhashable map[any]any keys", func(t *testing.T) {
		var cases = []struct {
			name string
			wire []byte
		}{
			{name: "binary key", wire: []byte{0x81, 0xc4, 0x01, 0x02, 0xc0}},
			{name: "array key", wire: []byte{0x81, 0x90, 0xc0}},
			{name: "map key", wire: []byte{0x81, 0x80, 0xc0}},
		}

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				var (
					target map[any]any
					err    = NewDecoder(bytes.NewReader(tt.wire)).Decode(&target)
				)

				if err != ErrTypeMismatch {
					t.Fatalf("Decode %s = %v, want ErrTypeMismatch", tt.name, err)
				}
			})
		}
	})
	t.Run("invalid and ext tags at depth boundary", func(t *testing.T) {
		var (
			prefix = bytes.Repeat([]byte{0x91}, maximumReflectionDepth/2)
			cases  = []struct {
				name    string
				tag     byte
				wantErr error
			}{
				{name: "reserved 0xc1", tag: 0xc1, wantErr: ErrInvalidFormat},
				{name: "ext8 0xc7", tag: 0xc7, wantErr: ErrUnsupportedType},
				{name: "ext32 0xc9", tag: 0xc9, wantErr: ErrUnsupportedType},
				{name: "fixext1 0xd4", tag: 0xd4, wantErr: ErrUnsupportedType},
				{name: "fixext16 0xd8", tag: 0xd8, wantErr: ErrUnsupportedType},
			}
		)

		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				var (
					wire   = append(append([]byte(nil), prefix...), tt.tag)
					target []any
					err    = NewDecoder(bytes.NewReader(wire)).Decode(&target)
				)

				if err != tt.wantErr {
					t.Fatalf("Decode %s at depth boundary = %v, want %v", tt.name, err, tt.wantErr)
				}
			})
		}
	})
}

func TestDecoderPublicMethods(t *testing.T) {
	var (
		typ  = reflect.TypeOf(&Decoder{})
		want = []string{"Close", "Decode"}
	)

	if typ.NumMethod() != len(want) {
		t.Fatalf("Decoder exposes %d methods, want %v", typ.NumMethod(), want)
	}

	for index, name := range want {
		if typ.Method(index).Name != name {
			t.Fatalf("Decoder method %d = %s, want %s", index, typ.Method(index).Name, name)
		}
	}
}

type (
	ptrBoolDecodee    bool
	ptrIntDecodee     int
	ptrUintDecodee    uint
	ptrFloat32Decodee float32
	ptrFloat64Decodee float64
	ptrStringDecodee  string
	ptrBytesDecodee   []byte
	ptrChanDecodee    chan int
	ptrStructDecodee  struct{ V int }
)

func (p *ptrBoolDecodee) DecodeMessagePack(r Reader) error {
	v, err := r.DecodeBool()
	*p = ptrBoolDecodee(v)
	return err
}

func (p *ptrIntDecodee) DecodeMessagePack(r Reader) error {
	v, err := r.DecodeInt64()
	*p = ptrIntDecodee(v)
	return err
}

func (p *ptrUintDecodee) DecodeMessagePack(r Reader) error {
	v, err := r.DecodeUint64()
	*p = ptrUintDecodee(v)
	return err
}

func (p *ptrFloat32Decodee) DecodeMessagePack(r Reader) error {
	v, err := r.DecodeFloat32()
	*p = ptrFloat32Decodee(v)
	return err
}

func (p *ptrFloat64Decodee) DecodeMessagePack(r Reader) error {
	v, err := r.DecodeFloat64()
	*p = ptrFloat64Decodee(v)
	return err
}

func (p *ptrStringDecodee) DecodeMessagePack(r Reader) error {
	v, err := r.DecodeString()
	*p = ptrStringDecodee(v)
	return err
}

func (p *ptrBytesDecodee) DecodeMessagePack(r Reader) error {
	v, err := r.DecodeBytes()
	*p = ptrBytesDecodee(v)
	return err
}

func (p *ptrChanDecodee) DecodeMessagePack(_ Reader) error { return ErrUnsupportedType }

func (p *ptrStructDecodee) DecodeMessagePack(r Reader) error {
	_, err := r.DecodeMapHeader()
	return err
}

type switchReaderHook struct {
	next io.Reader
}

func (h *switchReaderHook) DecodeMessagePack(r Reader) error {
	if h.next != nil {
		r.Reset(h.next)
	}

	return r.DecodeNil()
}

func TestDecoderCoverageEdges(t *testing.T) {
	t.Run("non-addressable decode fallbacks via reflectedDecoder", func(t *testing.T) {
		var encode = func(v any) []byte {
			var buf bytes.Buffer
			if err := NewEncoder(&buf).Encode(v); err != nil {
				t.Fatal(err)
			}

			return buf.Bytes()
		}

		// Direct calls hit plan.decode helpers that fast-path dispatch skips for addressable values.
		var (
			d   = Decoder{reflected: reflectedDecoder{reader: *NewReader(nil), remainingVisits: maximumReflectionVisits}}
			b   bool
			i   int
			u   uint
			f32 float32
			f64 float64
			s   string
			by  []byte
			p   *int
			st  struct{ A int }
			err error
		)

		d.reflected.reader.Reset(bytes.NewReader(encode(true)))
		if err = d.reflected.decodeBool(nil, reflect.ValueOf(&b).Elem(), 0xc3, 0); err != nil || !b {
			t.Fatalf("decodeBool = (%t, %v)", b, err)
		}

		d.reflected.reader.Reset(bytes.NewReader(encode(-7)))
		if err = d.reflected.decodeInt(nil, reflect.ValueOf(&i).Elem(), 0xe9, 0); err != nil || i != -7 {
			t.Fatalf("decodeInt = (%d, %v)", i, err)
		}

		d.reflected.reader.Reset(bytes.NewReader(encode(uint64(9))))
		if err = d.reflected.decodeUint(nil, reflect.ValueOf(&u).Elem(), 0x09, 0); err != nil || u != 9 {
			t.Fatalf("decodeUint = (%d, %v)", u, err)
		}

		d.reflected.reader.Reset(bytes.NewReader(encode(float32(1.5))))
		if err = d.reflected.decodeFloat(nil, reflect.ValueOf(&f32).Elem(), 0xca, 0); err != nil || f32 != 1.5 {
			t.Fatalf("decodeFloat32 = (%v, %v)", f32, err)
		}

		d.reflected.reader.Reset(bytes.NewReader(encode(float64(2.5))))
		if err = d.reflected.decodeFloat(nil, reflect.ValueOf(&f64).Elem(), 0xcb, 0); err != nil || f64 != 2.5 {
			t.Fatalf("decodeFloat64 = (%v, %v)", f64, err)
		}

		d.reflected.reader.Reset(bytes.NewReader(encode("hi")))
		if err = d.reflected.decodeString(nil, reflect.ValueOf(&s).Elem(), 0xa2, 0); err != nil || s != "hi" {
			t.Fatalf("decodeString = (%q, %v)", s, err)
		}

		d.reflected.reader.Reset(bytes.NewReader(encode([]byte("xy"))))
		if err = d.reflected.decodeBytes(nil, reflect.ValueOf(&by).Elem(), 0xc4, 0); err != nil || string(by) != "xy" {
			t.Fatalf("decodeBytes = (%q, %v)", by, err)
		}

		if err = d.reflected.decodeUnsupported(nil, reflect.Value{}, 0xc0, 0); !errors.Is(err, ErrUnsupportedType) {
			t.Fatalf("decodeUnsupported = %v", err)
		}

		var iv int
		p = &iv
		d.reflected.reader.Reset(bytes.NewReader(encode(42)))
		if err = d.reflected.decodePointer(loadReflectionPlan(reflect.TypeFor[*int]()), reflect.ValueOf(&p).Elem(), 0x2a, 0); err != nil || *p != 42 {
			t.Fatalf("decodePointer = (%v, %v)", p, err)
		}

		d.reflected.reader.Reset(bytes.NewReader(encode(map[string]any{"A": 12})))
		if err = d.reflected.decodeStructPlan(loadReflectionPlan(reflect.TypeFor[struct{ A int }]()), reflect.ValueOf(&st).Elem(), 0x81, 0); err != nil || st.A != 12 {
			t.Fatalf("decodeStructPlan = (%+v, %v)", st, err)
		}

		var badF32 = float32(0)
		setFloat32Value(reflect.ValueOf(&badF32).Elem(), 3.25)
	})

	t.Run("fixed arrays all scalar element kinds and errors", func(t *testing.T) {
		type allArrays struct {
			B   [2]bool
			I   [2]int
			I64 [2]int64
			U   [2]uint
			U64 [2]uint64
			F32 [2]float32
			F64 [2]float64
			S   [2]string
			N   [2]struct{ X int }
		}

		var (
			in = allArrays{
				B:   [2]bool{true, false},
				I:   [2]int{-1, 2},
				I64: [2]int64{-100, 200},
				U:   [2]uint{1, 2},
				U64: [2]uint64{3, 4},
				F32: [2]float32{1.5, -2.5},
				F64: [2]float64{3.25, -4.5},
				S:   [2]string{"a", "b"},
				N:   [2]struct{ X int }{{X: 1}, {X: 2}},
			}
			buf bytes.Buffer
			out allArrays
		)

		if err := NewEncoder(&buf).Encode(&in); err != nil {
			t.Fatal(err)
		}

		if err := NewDecoder(bytes.NewReader(buf.Bytes())).Decode(&out); err != nil || !reflect.DeepEqual(out, in) {
			t.Fatalf("allArrays roundtrip = (%+v, %v)", out, err)
		}

		var wrongLen [3]int
		if err := NewDecoder(bytes.NewReader([]byte{0x91, 0x01})).Decode(&wrongLen); !errors.Is(err, ErrTypeMismatch) {
			t.Fatalf("wrongLen err = %v", err)
		}
	})

	t.Run("map[string]any single and generic batched all leaf tags", func(t *testing.T) {
		var (
			f32bits [4]byte
			f64bits [8]byte
			entries = []struct {
				k   string
				raw []byte
			}{
				{k: "nil", raw: []byte{0xc0}},
				{k: "pos", raw: []byte{0x07}},
				{k: "neg", raw: []byte{0xe5}},
				{k: "bf", raw: []byte{0xc2}},
				{k: "bt", raw: []byte{0xc3}},
				{k: "u8", raw: []byte{0xcc, 0xc8}},
				{k: "u16s", raw: []byte{0xcd, 0x00, 0x42}},
				{k: "u16", raw: []byte{0xcd, 0x02, 0x00}},
				{k: "u32", raw: []byte{0xce, 0x00, 0x01, 0x00, 0x00}},
				{k: "u64", raw: []byte{0xcf, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00}},
				{k: "i8", raw: []byte{0xd0, 0xfe}},
				{k: "i16", raw: []byte{0xd1, 0xff, 0x00}},
				{k: "i32", raw: []byte{0xd2, 0xff, 0xff, 0x00, 0x00}},
				{k: "i64", raw: []byte{0xd3, 0xff, 0xff, 0xff, 0xff, 0x00, 0x00, 0x00, 0x00}},
				{k: "es", raw: []byte{0xa0}},
				{k: "fs", raw: appendSafetyString(nil, "hi")},
				{k: "s8", raw: appendSafetyString(nil, strings.Repeat("a", 40))},
				{k: "s16", raw: appendSafetyString(nil, strings.Repeat("b", 300))},
				{k: "bin", raw: []byte{0xc4, 0x02, 0xde, 0xad}},
				{k: "arr", raw: []byte{0x92, 0x01, 0x02}},
				{k: "map", raw: []byte{0x81, 0xa1, 'x', 0x09}},
			}
		)

		binary.BigEndian.PutUint32(f32bits[:], math.Float32bits(1.5))
		binary.BigEndian.PutUint64(f64bits[:], math.Float64bits(2.5))
		entries = append(entries,
			struct {
				k   string
				raw []byte
			}{k: "f32", raw: append([]byte{0xca}, f32bits[:]...)},
			struct {
				k   string
				raw []byte
			}{k: "f64", raw: append([]byte{0xcb}, f64bits[:]...)},
		)

		// Single-entry maps across buffer, reader, and generic backends.
		for _, entry := range entries {
			var wire = appendSafetyMapHeader(nil, 1)
			wire = appendSafetyString(wire, entry.k)
			wire = append(wire, entry.raw...)
			for _, mode := range []string{"buffer", "reader", "generic"} {
				var out map[string]any
				var dec *Decoder
				switch mode {
				case "buffer":
					dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), wire...)))
				case "reader":
					dec = NewDecoder(bytes.NewReader(wire))
				default:
					dec = NewDecoder(&decoderTestReader{data: wire, maxRead: 2})
				}

				if err := dec.Decode(&out); err != nil || len(out) != 1 {
					t.Fatalf("single %s/%s = (%+v, %v)", mode, entry.k, out, err)
				}
			}
		}

		// Large multi-entry map (> stringMapSlabBatch) across all 3 backends including outlier key & nested containers.
		var bigEntries = append(entries,
			struct {
				k   string
				raw []byte
			}{k: strings.Repeat("O", stringSlabMaxItem+12), raw: []byte{0x01}},
			struct {
				k   string
				raw []byte
			}{k: "extra0", raw: []byte{0xa0}},
		)
		for len(bigEntries) < stringMapSlabBatch+6 {
			bigEntries = append(bigEntries, struct {
				k   string
				raw []byte
			}{k: fmt.Sprintf("pad-%02d", len(bigEntries)), raw: []byte{0x01}})
		}

		var wire = appendSafetyMapHeader(nil, uint32(len(bigEntries)))
		for _, entry := range bigEntries {
			wire = appendSafetyString(wire, entry.k)
			wire = append(wire, entry.raw...)
		}

		for _, mode := range []string{"buffer", "reader", "generic"} {
			var (
				out map[string]any
				dec *Decoder
			)

			switch mode {
			case "buffer":
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), wire...)))
			case "reader":
				dec = NewDecoder(bytes.NewReader(wire))
			default:
				dec = NewDecoder(&decoderTestReader{data: wire, maxRead: 3})
			}

			if err := dec.Decode(&out); err != nil || len(out) != len(bigEntries) {
				t.Fatalf("batched %s = (len %d, %v)", mode, len(out), err)
			}
		}

		// []any across all leaf tags on buffer, reader, and generic.
		var arrWire = []byte{0xdc, 0x00, byte(len(entries))}
		for _, entry := range entries {
			arrWire = append(arrWire, entry.raw...)
		}

		for _, mode := range []string{"buffer", "reader", "generic"} {
			var (
				out []any
				dec *Decoder
			)

			switch mode {
			case "buffer":
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), arrWire...)))
			case "reader":
				dec = NewDecoder(bytes.NewReader(arrWire))
			default:
				dec = NewDecoder(&decoderTestReader{data: arrWire, maxRead: 2})
			}

			if err := dec.Decode(&out); err != nil || len(out) != len(entries) {
				t.Fatalf("[]any %s = (len %d, %v)", mode, len(out), err)
			}
		}

		// Generic map[string]any limit and invalid tag rejections.
		var overStr8 = appendSafetyMapHeader(nil, 2)
		overStr8 = appendSafetyString(overStr8, "a")
		overStr8 = appendSafetyString(overStr8, strings.Repeat("x", 40))
		overStr8 = appendSafetyString(overStr8, "b")
		overStr8 = append(overStr8, 0x01)
		var ldec = NewDecoder(&decoderTestReader{data: overStr8})
		_ = ldec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 5})
		var mout map[string]any
		if err := ldec.Decode(&mout); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("generic map[string]any str8 limit err = %v", err)
		}

		var badTag = appendSafetyMapHeader(nil, 2)
		badTag = appendSafetyString(badTag, "a")
		badTag = append(badTag, 0xc1)
		badTag = appendSafetyString(badTag, "b")
		badTag = append(badTag, 0x01)
		if err := NewDecoder(&decoderTestReader{data: badTag}).Decode(&mout); !errors.Is(err, ErrInvalidFormat) {
			t.Fatalf("generic map[string]any 0xc1 err = %v", err)
		}
	})

	t.Run("struct remaining scalar slow and hook reentrancy", func(t *testing.T) {
		type slowStruct struct {
			Hook switchReaderHook
			U64  uint64
			I64  int64
			U    uint
			I    int
			F32  float32
			F64  float64
			B    bool
			S    string
			Tags []string
		}

		var (
			tail bytes.Buffer
			enc  = NewEncoder(&tail)
		)

		_ = enc.Encode(nil)
		var wire = appendSafetyMapHeader(nil, 11)
		wire = appendSafetyString(wire, "Hook")
		wire = append(wire, 0xc0)
		wire = appendSafetyString(wire, "Unknown")
		wire = append(wire, 0x01)
		wire = appendSafetyString(wire, "U64")
		wire = append(wire, 0x05)
		wire = appendSafetyString(wire, "I64")
		wire = append(wire, 0xe1)
		wire = appendSafetyString(wire, "U")
		wire = append(wire, 0x06)
		wire = appendSafetyString(wire, "I")
		wire = append(wire, 0xe2)
		var f32b [4]byte
		var f64b [8]byte
		binary.BigEndian.PutUint32(f32b[:], math.Float32bits(1.5))
		binary.BigEndian.PutUint64(f64b[:], math.Float64bits(2.5))
		wire = appendSafetyString(wire, "F32")
		wire = append(append(wire, 0xca), f32b[:]...)
		wire = appendSafetyString(wire, "F64")
		wire = append(append(wire, 0xcb), f64b[:]...)
		wire = appendSafetyString(wire, "B")
		wire = append(wire, 0xc3)
		wire = appendSafetyString(wire, "S")
		wire = appendSafetyString(wire, "done")
		wire = appendSafetyString(wire, "Tags")
		wire = append(wire, 0x92)
		wire = appendSafetyString(wire, "x")
		wire = appendSafetyString(wire, "y")

		// Run on buffer, reader, and generic (hook switches reader mid-struct!).
		var target slowStruct
		if err := NewDecoder(bytes.NewBuffer(append([]byte(nil), wire...))).Decode(&target); err != nil {
			t.Fatalf("buffer slowStruct = %v", err)
		}

		if err := NewDecoder(bytes.NewReader(wire)).Decode(&target); err != nil {
			t.Fatalf("reader slowStruct = %v", err)
		}

		if err := NewDecoder(&decoderTestReader{data: wire, maxRead: 2}).Decode(&target); err != nil {
			t.Fatalf("generic slowStruct = %v", err)
		}

		// Re-entrancy via hook resetting reader.
		target.Hook.next = bytes.NewReader([]byte{0xc0})
		var hookWire = appendSafetyMapHeader(nil, 1)
		hookWire = appendSafetyString(hookWire, "Hook")
		hookWire = append(hookWire, 0xc0)
		if err := NewDecoder(&decoderTestReader{data: hookWire}).Decode(&target); err != nil {
			t.Fatalf("hook reset struct = %v", err)
		}
	})

	t.Run("decodeConcrete nil pointers, overflow checks, and all types", func(t *testing.T) {
		var (
			encode = func(v any) []byte {
				var buf bytes.Buffer
				if err := NewEncoder(&buf).Encode(v); err != nil {
					t.Fatal(err)
				}

				return buf.Bytes()
			}
			b    bool
			i    int
			i8   int8
			i16  int16
			i32  int32
			i64  int64
			u    uint
			u8   uint8
			u16  uint16
			u32  uint32
			u64  uint64
			up   uintptr
			f32  float32
			f64  float64
			s    string
			by   []byte
			ss   []string
			si   []int
			si6  []int64
			su6  []uint64
			sf6  []float64
			sb   []bool
			sa   []any
			mss  map[string]string
			msi  map[string]int
			msi6 map[string]int64
			msu6 map[string]uint64
			msf6 map[string]float64
			msb  map[string]bool
			msa  map[string]any
			maa  map[any]any
			anyV any
		)

		for _, tc := range []struct {
			in  any
			dst any
		}{
			{true, &b}, {-1, &i}, {int8(-2), &i8}, {int16(-300), &i16}, {int32(-40000), &i32}, {int64(-1 << 40), &i64},
			{uint(1), &u}, {uint8(200), &u8}, {uint16(40000), &u16}, {uint32(1 << 24), &u32}, {uint64(1 << 40), &u64}, {uintptr(7), &up},
			{float32(1.5), &f32}, {float64(2.5), &f64}, {"hi", &s}, {[]byte("b"), &by},
			{[]string{"a"}, &ss}, {[]int{1}, &si}, {[]int64{2}, &si6}, {[]uint64{3}, &su6}, {[]float64{1.5}, &sf6}, {[]bool{true}, &sb}, {[]any{1}, &sa},
			{map[string]string{"a": "b"}, &mss}, {map[string]int{"a": 1}, &msi}, {map[string]int64{"a": 2}, &msi6},
			{map[string]uint64{"a": 3}, &msu6}, {map[string]float64{"a": 1.5}, &msf6}, {map[string]bool{"a": true}, &msb},
			{map[string]any{"a": "v"}, &msa}, {map[any]any{1: "v"}, &maa}, {nil, &anyV},
		} {
			var wire = encode(tc.in)
			if err := NewDecoder(bytes.NewReader(wire)).Decode(tc.dst); err != nil {
				t.Fatalf("Decode(%T) = %v", tc.dst, err)
			}
		}

		// Overflow checks on concrete narrowing pointers.
		for _, tc := range []struct {
			in  any
			dst any
		}{
			{int64(200), &i8}, {int64(40000), &i16}, {int64(1 << 40), &i32},
			{uint64(300), &u8}, {uint64(70000), &u16}, {uint64(1 << 40), &u32},
		} {
			if err := NewDecoder(bytes.NewReader(encode(tc.in))).Decode(tc.dst); !errors.Is(err, ErrOverflow) {
				t.Fatalf("overflow Decode(%T) = %v, want ErrOverflow", tc.dst, err)
			}
		}

		// Typed nil pointers fall through decodeConcrete cleanly.
		for _, nilDst := range []any{
			(*bool)(nil), (*int)(nil), (*int8)(nil), (*int16)(nil), (*int32)(nil), (*int64)(nil),
			(*uint)(nil), (*uint8)(nil), (*uint16)(nil), (*uint32)(nil), (*uint64)(nil), (*uintptr)(nil),
			(*float32)(nil), (*float64)(nil), (*string)(nil), (*[]byte)(nil),
			(*[]string)(nil), (*[]int)(nil), (*[]int64)(nil), (*[]uint64)(nil), (*[]float64)(nil), (*[]bool)(nil), (*[]any)(nil),
			(*map[string]string)(nil), (*map[string]int)(nil), (*map[string]int64)(nil),
			(*map[string]uint64)(nil), (*map[string]float64)(nil), (*map[string]bool)(nil),
			(*map[string]any)(nil), (*map[any]any)(nil), (*any)(nil),
		} {
			if err := NewDecoder(bytes.NewReader([]byte{0xc0})).Decode(nilDst); err == nil {
				t.Fatalf("expected error decoding into typed nil %T", nilDst)
			}
		}

		// Non-nil *any target falls through decodeConcrete.
		var preset any = int64(0)
		if err := NewDecoder(bytes.NewReader(encode(int64(77)))).Decode(&preset); err != nil {
			t.Fatalf("preset *any = %v", err)
		}

		// Struct decoding generic fallback with nil map, unknown fields, and nested concrete fields.
		type richStruct struct {
			hidden int
			SS     []string
			SI     []int
			SI6    []int64
			SU6    []uint64
			SF6    []float64
			SB     []bool
			SA     []any
			MSS    map[string]string
			MSI    map[string]int
			MSI6   map[string]int64
			MSU6   map[string]uint64
			MSF6   map[string]float64
			MSB    map[string]bool
			MSA    map[string]any
			MAA    map[any]any
			F32    float32
		}

		var rs = richStruct{
			SS: []string{"a", "b"}, SI: []int{1}, SI6: []int64{2}, SU6: []uint64{3}, SF6: []float64{1.5},
			SB: []bool{true}, SA: []any{1, "x"},
			MSS: map[string]string{"k": "v"}, MSI: map[string]int{"k": 1}, MSI6: map[string]int64{"k": 2},
			MSU6: map[string]uint64{"k": 3}, MSF6: map[string]float64{"k": 1.5}, MSB: map[string]bool{"k": true},
			MSA: map[string]any{"k": "v"}, MAA: map[any]any{1: "v"}, F32: 1.5,
		}
		_ = rs.hidden
		var wire = encode(&rs)
		for _, mode := range []string{"buffer", "reader", "generic"} {
			var out richStruct
			var dec *Decoder
			switch mode {
			case "buffer":
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), wire...)))
			case "reader":
				dec = NewDecoder(bytes.NewReader(wire))
			default:
				dec = NewDecoder(&decoderTestReader{data: wire, maxRead: 3})
			}

			if err := dec.Decode(&out); err != nil {
				t.Fatalf("richStruct %s = %v", mode, err)
			}
		}

		// Named map decode + map[int]string generic map + invalid key.
		type namedMap map[int]string
		var nm namedMap
		if err := NewDecoder(bytes.NewReader(encode(map[int]string{1: "one", 2: "two"}))).Decode(&nm); err != nil || nm[1] != "one" {
			t.Fatalf("namedMap = (%+v, %v)", nm, err)
		}

		if err := NewDecoder(bytes.NewReader([]byte{0xc0})).Decode(&nm); err != nil || nm != nil {
			t.Fatalf("nil namedMap = (%+v, %v)", nm, err)
		}

		if err := NewDecoder(bytes.NewReader([]byte{0x80})).Decode(&nm); err != nil || len(nm) != 0 {
			t.Fatalf("empty namedMap = (%+v, %v)", nm, err)
		}

		// Decode into nil *struct pointer (decodePointerFast).
		type node struct {
			V int
			N *node
		}

		var np *node
		var nwire = encode(&node{V: 1, N: &node{V: 2}})
		if err := NewDecoder(bytes.NewReader(nwire)).Decode(&np); err != nil || np == nil || np.N == nil || np.N.V != 2 {
			t.Fatalf("node ptr decode = (%+v, %v)", np, err)
		}

		// decodeStruct with non-addressable or nil struct payload.
		var emptyNode node
		if err := NewDecoder(bytes.NewReader([]byte{0x80})).Decode(&emptyNode); err != nil {
			t.Fatalf("empty node = %v", err)
		}

		// decodeMapStringAnyGenericBatched slab overflow (near 1024B).
		var slabWire = appendSafetyMapHeader(nil, 4)
		slabWire = appendSafetyString(slabWire, strings.Repeat("a", 400))
		slabWire = appendSafetyString(slabWire, strings.Repeat("b", 400))
		slabWire = appendSafetyString(slabWire, strings.Repeat("c", 400))
		slabWire = appendSafetyString(slabWire, strings.Repeat("d", 400))
		slabWire = appendSafetyString(slabWire, strings.Repeat("e", 512))
		slabWire = appendSafetyString(slabWire, strings.Repeat("f", 512))
		slabWire = appendSafetyString(slabWire, "tail")
		slabWire = append(slabWire, 0x01)
		for _, mode := range []string{"buffer", "reader", "generic"} {
			var out map[string]any
			var dec *Decoder
			switch mode {
			case "buffer":
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), slabWire...)))
			case "reader":
				dec = NewDecoder(bytes.NewReader(slabWire))
			default:
				dec = NewDecoder(&decoderTestReader{data: slabWire, maxRead: 7})
			}

			if err := dec.Decode(&out); err != nil || len(out) != 4 {
				t.Fatalf("slab overflow map[string]any %s = (len %d, %v)", mode, len(out), err)
			}
		}

		// decodeMapStringAnyGenericBatched & Reader/Buffer str8 value slab-move.
		var str8Wire = appendSafetyMapHeader(nil, 5)
		str8Wire = appendSafetyString(str8Wire, strings.Repeat("k", 250))
		str8Wire = appendSafetyString(str8Wire, strings.Repeat("v", 240))
		str8Wire = appendSafetyString(str8Wire, strings.Repeat("m", 250))
		str8Wire = appendSafetyString(str8Wire, strings.Repeat("w", 240))
		str8Wire = appendSafetyString(str8Wire, strings.Repeat("n", 250))
		str8Wire = appendSafetyString(str8Wire, strings.Repeat("x", 240))
		str8Wire = appendSafetyString(str8Wire, "last")
		str8Wire = append(str8Wire, 0xd9, 0x00)
		str8Wire = appendSafetyString(str8Wire, "end")
		str8Wire = append(str8Wire, 0x01)
		for _, mode := range []string{"buffer", "reader", "generic"} {
			var out map[string]any
			var dec *Decoder
			switch mode {
			case "buffer":
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), str8Wire...)))
			case "reader":
				dec = NewDecoder(bytes.NewReader(str8Wire))
			default:
				dec = NewDecoder(&decoderTestReader{data: str8Wire, maxRead: 7})
			}

			if err := dec.Decode(&out); err != nil || len(out) != 5 {
				t.Fatalf("str8 slab map[string]any %s = (len %d, %v)", mode, len(out), err)
			}
		}

		// Error & boundary coverage for map[string]any generic batched & []any.
		var truncMaps = [][]byte{
			appendSafetyMapHeader(nil, 2),
			{0x82, 0xa1, 'a'},
			{0x82, 0xa1, 'a', 0xcc},
			{0x82, 0xa1, 'a', 0xcd, 0x01},
			{0x82, 0xa1, 'a', 0xce, 0x01, 0x02},
			{0x82, 0xa1, 'a', 0xcf, 0x01, 0x02},
			{0x82, 0xa1, 'a', 0xd0},
			{0x82, 0xa1, 'a', 0xd1, 0x01},
			{0x82, 0xa1, 'a', 0xd2, 0x01, 0x02},
			{0x82, 0xa1, 'a', 0xd3, 0x01, 0x02},
			{0x82, 0xa1, 'a', 0xca, 0x01, 0x02},
			{0x82, 0xa1, 'a', 0xcb, 0x01, 0x02},
			{0x82, 0xa1, 'a', 0xd9},
			{0x82, 0xa1, 'a', 0xd9, 0x03, 'x'},
			{0x82, 0xa1, 'a', 0xa3, 'x'},
		}
		for idx, w := range truncMaps {
			var out map[string]any
			if err := NewDecoder(&decoderTestReader{data: w}).Decode(&out); err == nil {
				t.Fatalf("truncMaps[%d] expected error", idx)
			}

			if err := NewDecoder(bytes.NewReader(w)).Decode(&out); err == nil {
				t.Fatalf("reader truncMaps[%d] expected error", idx)
			}

			if err := NewDecoder(bytes.NewBuffer(append([]byte(nil), w...))).Decode(&out); err == nil {
				t.Fatalf("buffer truncMaps[%d] expected error", idx)
			}
		}

		// []any slab flush boundary on buffer and reader.
		var bigAnySlice = []byte{0xdc, 0x00, 0x06}
		bigAnySlice = appendSafetyString(bigAnySlice, strings.Repeat("a", 500))
		bigAnySlice = appendSafetyString(bigAnySlice, strings.Repeat("b", 500))
		bigAnySlice = appendSafetyString(bigAnySlice, strings.Repeat("c", 500))
		bigAnySlice = appendSafetyString(bigAnySlice, strings.Repeat("d", 500))
		bigAnySlice = appendSafetyString(bigAnySlice, strings.Repeat("e", 500))
		bigAnySlice = appendSafetyString(bigAnySlice, strings.Repeat("f", stringSlabMaxItem+20))
		for _, mode := range []string{"buffer", "reader", "generic"} {
			var out []any
			var dec *Decoder
			switch mode {
			case "buffer":
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), bigAnySlice...)))
			case "reader":
				dec = NewDecoder(bytes.NewReader(bigAnySlice))
			default:
				dec = NewDecoder(&decoderTestReader{data: bigAnySlice, maxRead: 7})
			}

			if err := dec.Decode(&out); err != nil || len(out) != 6 {
				t.Fatalf("bigAnySlice %s = (len %d, %v)", mode, len(out), err)
			}
		}

		// Non-nil interface and depth boundary on decodeStruct / decodeFixedArray.
		type wrapped struct {
			S string
		}
		var (
			iface any = &wrapped{}
			wbuf  bytes.Buffer
		)

		_ = NewEncoder(&wbuf).Encode(&wrapped{S: "ok"})
		if err := NewDecoder(bytes.NewReader(wbuf.Bytes())).Decode(&iface); err != nil {
			t.Fatalf("non-nil interface decode = %v", err)
		}

		// Generic struct with []string nil, empty, and reused slice.
		type withTags struct {
			Tags []string
		}
		var wt = withTags{Tags: []string{"old1", "old2", "old3"}}
		for _, tagsWire := range [][]byte{
			{0x81, 0xa4, 'T', 'a', 'g', 's', 0xc0},
			{0x81, 0xa4, 'T', 'a', 'g', 's', 0x90},
			{0x81, 0xa4, 'T', 'a', 'g', 's', 0x91, 0xa1, 'n'},
		} {
			if err := NewDecoder(&decoderTestReader{data: tagsWire, maxRead: 2}).Decode(&wt); err != nil {
				t.Fatalf("withTags generic = %v", err)
			}

			if err := NewDecoder(bytes.NewReader(tagsWire)).Decode(&wt); err != nil {
				t.Fatalf("withTags reader = %v", err)
			}

			if err := NewDecoder(bytes.NewBuffer(append([]byte(nil), tagsWire...))).Decode(&wt); err != nil {
				t.Fatalf("withTags buffer = %v", err)
			}
		}
	})
}
