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
	t.Run("typed nil pointers", testDecoderTypedNilTargets)
	t.Run("truncated large declared slice count", testDecoderTruncatedSliceCount)
	t.Run("unhashable map[any]any keys", testDecoderUnhashableKeys)
	t.Run("invalid and ext tags at depth boundary", testDecoderDepthBoundaryTags)
}

func testDecoderTypedNilTargets(t *testing.T) {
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
}

func testDecoderTruncatedSliceCount(t *testing.T) {
	var (
		wire  = []byte{0xdd, 0x00, 0x0f, 0x00, 0x00}
		items []int64
		err   = NewDecoder(bytes.NewReader(wire)).Decode(&items)
	)

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Decode truncated large slice = %v, want io.ErrUnexpectedEOF", err)
	}
}

func testDecoderUnhashableKeys(t *testing.T) {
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
}

func testDecoderDepthBoundaryTags(t *testing.T) {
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

func TestDecoderCoverageEdges(t *testing.T) {
	t.Run("non-addressable decode fallbacks via reflectedDecoder", testDecoderNonAddressableFallbacks)
	t.Run("fixed arrays all scalar element kinds and errors", testDecoderScalarArrays)
	t.Run("map[string]any single and generic batched all leaf tags", testDecoderDynamicMapLeaves)
	t.Run("struct remaining scalar slow and hook reentrancy", testDecoderRemainingFields)
	t.Run("decodeConcrete nil pointers, overflow checks, and all types", testDecoderConcreteTargets)
}

func testDecoderNonAddressableFallbacks(t *testing.T) {
	var encode = func(v any) (wireBytes []byte) {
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
}

func testDecoderScalarArrays(t *testing.T) {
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
}

func testDecoderDynamicMapLeaves(t *testing.T) {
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
}

func testDecoderRemainingFields(t *testing.T) {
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
	var (
		f32b [4]byte
		f64b [8]byte
	)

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
}

func testDecoderConcreteTargets(t *testing.T) {
	checkDecoderScalarTargets(t)
	checkDecoderStructContainers(t)
	checkDecoderDynamicMapSlabs(t)
	checkDecoderDynamicTruncation(t)
	checkDecoderInterfaceAndStringSlice(t)
}

func checkDecoderScalarTargets(t *testing.T) {
	var (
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
		var wire = encodeDecoderFixture(t, tc.in)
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
		if err := NewDecoder(bytes.NewReader(encodeDecoderFixture(t, tc.in))).Decode(tc.dst); !errors.Is(err, ErrOverflow) {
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
	if err := NewDecoder(bytes.NewReader(encodeDecoderFixture(t, int64(77)))).Decode(&preset); err != nil {
		t.Fatalf("preset *any = %v", err)
	}
}

func checkDecoderStructContainers(t *testing.T) {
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
	var wire = encodeDecoderFixture(t, &rs)
	for _, mode := range []string{"buffer", "reader", "generic"} {
		var (
			out richStruct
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

		if err := dec.Decode(&out); err != nil {
			t.Fatalf("richStruct %s = %v", mode, err)
		}
	}

	// Named map decode + map[int]string generic map + invalid key.
	type namedMap map[int]string
	var nm namedMap
	if err := NewDecoder(bytes.NewReader(encodeDecoderFixture(t, map[int]string{1: "one", 2: "two"}))).Decode(&nm); err != nil || nm[1] != "one" {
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

	var (
		np    *node
		nwire = encodeDecoderFixture(t, &node{V: 1, N: &node{V: 2}})
	)

	if err := NewDecoder(bytes.NewReader(nwire)).Decode(&np); err != nil || np == nil || np.N == nil || np.N.V != 2 {
		t.Fatalf("node ptr decode = (%+v, %v)", np, err)
	}

	// decodeStruct with non-addressable or nil struct payload.
	var emptyNode node
	if err := NewDecoder(bytes.NewReader([]byte{0x80})).Decode(&emptyNode); err != nil {
		t.Fatalf("empty node = %v", err)
	}
}

func checkDecoderDynamicMapSlabs(t *testing.T) {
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
		var (
			out map[string]any
			dec *Decoder
		)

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
		var (
			out map[string]any
			dec *Decoder
		)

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
}

func checkDecoderDynamicTruncation(t *testing.T) {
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
		var (
			out []any
			dec *Decoder
		)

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
}

func checkDecoderInterfaceAndStringSlice(t *testing.T) {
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
}

func TestDecoderCoverageEdgesSweep(t *testing.T) {
	t.Run("decodeStruct non-cursor path and all field kinds", testDecoderStructFallback)
	t.Run("single-element []any buffer and reader all wire tags", testDecoderSingleDynamicElement)
	t.Run("concrete slice generic errors, fixed arrays, and decodeConcrete nil/depth", testDecoderContainerErrors)
	t.Run("struct cursor []string field edges across all 3 backends", testDecoderStringSliceFields)
}

func testDecoderStructFallback(t *testing.T) {
	type inner struct{ X int }
	type fullStruct struct {
		U64 uint64
		I64 int64
		S   string
		B   bool
		F64 float64
		U8  uint8
		I8  int8
		F32 float32
		N   inner
		By  []byte
		Arr [2]int
		SS  []string
	}

	var (
		in = fullStruct{
			U64: 1 << 40,
			I64: -1 << 40,
			S:   "hello",
			B:   true,
			F64: 2.5,
			U8:  200,
			I8:  -42,
			F32: 1.5,
			N:   inner{X: 9},
			By:  []byte("bytes"),
			Arr: [2]int{3, 4},
			SS:  []string{"a", "b"},
		}
		wire = encodeDecoderFixture(t, map[string]any{
			"U64": in.U64, "I64": in.I64, "S": in.S, "B": in.B,
			"F64": in.F64, "U8": in.U8, "I8": in.I8, "F32": in.F32,
			"N": map[string]any{"X": 9}, "By": in.By, "Arr": []int{3, 4}, "SS": in.SS,
			"Unknown": "skip-me",
		})
	)

	var (
		plan = loadReflectionPlan(reflect.TypeFor[fullStruct]())
		out  fullStruct
		d    = newFixtureDecoder(wire)
	)

	// Force hasTag=true so decodeStruct takes its non-cursor fallback path.
	var tag, err = d.reader.peekTag()
	if err != nil {
		t.Fatal(err)
	}

	d.reader.state.hasTag = true
	d.reader.state.tag = tag
	if err = d.decodeStruct(reflect.ValueOf(&out).Elem(), plan.fields, plan.fieldsByName, 0); err != nil {
		t.Fatalf("decodeStruct non-cursor = %v", err)
	}

	// Direct error/overflow/limit checks on decodeStruct non-cursor path.
	for _, tc := range []struct {
		name   string
		wire   []byte
		visits uint64
		depth  int
		want   error
	}{
		{name: "bad-header", wire: []byte{0x01}, visits: 10, want: ErrTypeMismatch},
		{name: "visit-header", wire: encodeDecoderFixture(t, map[string]any{"U64": 1}), visits: 1, want: ErrLimitExceeded},
		{name: "max-depth", wire: encodeDecoderFixture(t, map[string]any{"U64": 1}), visits: 10, depth: maximumReflectionDepth - 1, want: ErrLimitExceeded},
		{name: "bad-key", wire: []byte{0x81, 0x01, 0x02}, visits: 10, want: ErrTypeMismatch},
		{name: "u64-err", wire: encodeDecoderFixture(t, map[string]any{"U64": "no"}), visits: 10, want: ErrTypeMismatch},
		{name: "i64-err", wire: encodeDecoderFixture(t, map[string]any{"I64": "no"}), visits: 10, want: ErrTypeMismatch},
		{name: "s-err", wire: encodeDecoderFixture(t, map[string]any{"S": 1}), visits: 10, want: ErrTypeMismatch},
		{name: "b-err", wire: encodeDecoderFixture(t, map[string]any{"B": 1}), visits: 10, want: ErrTypeMismatch},
		{name: "f64-err", wire: encodeDecoderFixture(t, map[string]any{"F64": "no"}), visits: 10, want: ErrTypeMismatch},
		{name: "u8-type", wire: encodeDecoderFixture(t, map[string]any{"U8": "no"}), visits: 10, want: ErrTypeMismatch},
		{name: "u8-overflow", wire: encodeDecoderFixture(t, map[string]any{"U8": 300}), visits: 10, want: ErrOverflow},
		{name: "i8-type", wire: encodeDecoderFixture(t, map[string]any{"I8": "no"}), visits: 10, want: ErrTypeMismatch},
		{name: "i8-overflow", wire: encodeDecoderFixture(t, map[string]any{"I8": 300}), visits: 10, want: ErrOverflow},
		{name: "f32-err", wire: encodeDecoderFixture(t, map[string]any{"F32": "no"}), visits: 10, want: ErrTypeMismatch},
		{name: "skip-err", wire: []byte{0x81, 0xa1, 'Z', 0xc1}, visits: 10, want: ErrInvalidFormat},
		{name: "nested-err", wire: encodeDecoderFixture(t, map[string]any{"N": "no"}), visits: 10, want: ErrTypeMismatch},
		{name: "bytes-err", wire: encodeDecoderFixture(t, map[string]any{"By": 1}), visits: 10, want: ErrTypeMismatch},
		{name: "arr-err", wire: encodeDecoderFixture(t, map[string]any{"Arr": 1}), visits: 10, want: ErrTypeMismatch},
		{name: "slice-err", wire: encodeDecoderFixture(t, map[string]any{"SS": 1}), visits: 10, want: ErrTypeMismatch},
	} {
		var dr = newFixtureDecoder(tc.wire)
		dr.remainingVisits = tc.visits
		if tg, e := dr.reader.peekTag(); e == nil {
			dr.reader.state.hasTag = true
			dr.reader.state.tag = tg
		}

		var dst fullStruct
		if err = dr.decodeStruct(reflect.ValueOf(&dst).Elem(), plan.fields, plan.fieldsByName, tc.depth); !errors.Is(err, tc.want) {
			t.Fatalf("decodeStruct(%s) = %v, want %v", tc.name, err, tc.want)
		}
	}

	// Out-of-order key match in decodeStruct non-cursor path.
	var ooWire = encodeDecoderFixture(t, map[string]any{"B": true, "U64": uint64(5)})
	d = newFixtureDecoder(ooWire)
	tag, _ = d.reader.peekTag()
	d.reader.state.hasTag = true
	d.reader.state.tag = tag
	if err = d.decodeStruct(reflect.ValueOf(&out).Elem(), plan.fields, plan.fieldsByName, 0); err != nil {
		t.Fatalf("decodeStruct out-of-order = %v", err)
	}

	// Direct decodeStructRemaining and decodeScalarFieldSlow across all kinds & errors.
	var rmWire = appendSafetyString(nil, "Unknown")
	rmWire = append(rmWire, 0x01)
	rmWire = appendSafetyString(rmWire, "U64")
	rmWire = append(rmWire, 0x07)
	rmWire = appendSafetyString(rmWire, "SS")
	rmWire = append(rmWire, 0x91, 0xa1, 'a')
	d = newFixtureDecoder(rmWire)
	if err = d.decodeStructRemaining(reflect.ValueOf(&out).Elem(), plan.fields, plan.fieldsByName, 0, 0, 3); err != nil {
		t.Fatalf("decodeStructRemaining = %v", err)
	}

	for _, tc := range []struct {
		name   string
		wire   []byte
		visits uint64
		count  uint32
	}{
		{name: "zero-visits", wire: []byte{0xa1, 'x', 0x01}, visits: 0, count: 1},
		{name: "bad-key", wire: []byte{0x01, 0x02}, visits: 10, count: 1},
		{name: "skip-zero", wire: appendSafetyString(nil, "Z"), visits: 1, count: 1},
		{name: "skip-err", wire: append(appendSafetyString(nil, "Z"), 0xc1), visits: 10, count: 1},
		{name: "scalar-zero", wire: appendSafetyString(nil, "U64"), visits: 1, count: 1},
		{name: "scalar-err", wire: append(appendSafetyString(nil, "U64"), 0xc1), visits: 10, count: 1},
		{name: "generic-err", wire: append(appendSafetyString(nil, "SS"), 0xc1), visits: 10, count: 1},
	} {
		d = newFixtureDecoder(tc.wire)
		d.remainingVisits = tc.visits
		if err = d.decodeStructRemaining(reflect.ValueOf(&out).Elem(), plan.fields, plan.fieldsByName, 0, 0, tc.count); err == nil {
			t.Fatalf("decodeStructRemaining(%s) expected error", tc.name)
		}
	}

	// decodeScalarFieldSlow all 8 kinds valid + error/overflow.
	var (
		u64 uint64
		i64 int64
		str string
		bl  bool
		f64 float64
		u8  uint8
		i8  int8
		f32 float32
	)

	for _, tc := range []struct {
		name string
		kind uint8
		dst  reflect.Value
		wire []byte
		ok   bool
	}{
		{name: "u64-ok", kind: planKindUint64, dst: reflect.ValueOf(&u64).Elem(), wire: []byte{0x05}, ok: true},
		{name: "u64-err", kind: planKindUint64, dst: reflect.ValueOf(&u64).Elem(), wire: []byte{0xc1}},
		{name: "i64-ok", kind: planKindInt64, dst: reflect.ValueOf(&i64).Elem(), wire: []byte{0xff}, ok: true},
		{name: "i64-err", kind: planKindInt64, dst: reflect.ValueOf(&i64).Elem(), wire: []byte{0xc1}},
		{name: "s-ok", kind: planKindString, dst: reflect.ValueOf(&str).Elem(), wire: []byte{0xa1, 'a'}, ok: true},
		{name: "s-err", kind: planKindString, dst: reflect.ValueOf(&str).Elem(), wire: []byte{0xc1}},
		{name: "b-ok", kind: planKindBool, dst: reflect.ValueOf(&bl).Elem(), wire: []byte{0xc3}, ok: true},
		{name: "b-err", kind: planKindBool, dst: reflect.ValueOf(&bl).Elem(), wire: []byte{0xc1}},
		{name: "f64-ok", kind: planKindFloat64, dst: reflect.ValueOf(&f64).Elem(), wire: encodeDecoderFixture(t, float64(1.5)), ok: true},
		{name: "f64-err", kind: planKindFloat64, dst: reflect.ValueOf(&f64).Elem(), wire: []byte{0xc1}},
		{name: "u8-ok", kind: planKindUint, dst: reflect.ValueOf(&u8).Elem(), wire: []byte{0x09}, ok: true},
		{name: "u8-ovf", kind: planKindUint, dst: reflect.ValueOf(&u8).Elem(), wire: encodeDecoderFixture(t, uint64(500))},
		{name: "u8-err", kind: planKindUint, dst: reflect.ValueOf(&u8).Elem(), wire: []byte{0xc1}},
		{name: "i8-ok", kind: planKindInt, dst: reflect.ValueOf(&i8).Elem(), wire: []byte{0xfe}, ok: true},
		{name: "i8-ovf", kind: planKindInt, dst: reflect.ValueOf(&i8).Elem(), wire: encodeDecoderFixture(t, int64(500))},
		{name: "i8-err", kind: planKindInt, dst: reflect.ValueOf(&i8).Elem(), wire: []byte{0xc1}},
		{name: "f32-ok", kind: planKindFloat32, dst: reflect.ValueOf(&f32).Elem(), wire: encodeDecoderFixture(t, float32(1.5)), ok: true},
		{name: "f32-err", kind: planKindFloat32, dst: reflect.ValueOf(&f32).Elem(), wire: []byte{0xc1}},
	} {
		d = newFixtureDecoder(tc.wire)
		err = d.decodeScalarFieldSlow(tc.dst, tc.kind)
		if tc.ok && err != nil {
			t.Fatalf("decodeScalarFieldSlow(%s) = %v", tc.name, err)
		}

		if !tc.ok && err == nil {
			t.Fatalf("decodeScalarFieldSlow(%s) expected error", tc.name)
		}
	}

	// decodePlanned direct error/overflow paths across all scalar kinds.
	for _, tc := range []struct {
		name string
		dst  reflect.Value
		wire []byte
		ok   bool
	}{
		{name: "u64-ok", dst: reflect.ValueOf(&u64).Elem(), wire: []byte{0x05}, ok: true},
		{name: "u64-err", dst: reflect.ValueOf(&u64).Elem(), wire: []byte{0xc1}},
		{name: "i64-ok", dst: reflect.ValueOf(&i64).Elem(), wire: []byte{0xff}, ok: true},
		{name: "i64-err", dst: reflect.ValueOf(&i64).Elem(), wire: []byte{0xc1}},
		{name: "s-ok", dst: reflect.ValueOf(&str).Elem(), wire: []byte{0xa1, 'a'}, ok: true},
		{name: "s-err", dst: reflect.ValueOf(&str).Elem(), wire: []byte{0xc1}},
		{name: "b-ok", dst: reflect.ValueOf(&bl).Elem(), wire: []byte{0xc3}, ok: true},
		{name: "b-err", dst: reflect.ValueOf(&bl).Elem(), wire: []byte{0xc1}},
		{name: "f64-ok", dst: reflect.ValueOf(&f64).Elem(), wire: encodeDecoderFixture(t, float64(1.5)), ok: true},
		{name: "f64-err", dst: reflect.ValueOf(&f64).Elem(), wire: []byte{0xc1}},
		{name: "u8-ovf", dst: reflect.ValueOf(&u8).Elem(), wire: encodeDecoderFixture(t, uint64(500))},
		{name: "u8-err", dst: reflect.ValueOf(&u8).Elem(), wire: []byte{0xc1}},
		{name: "i8-ovf", dst: reflect.ValueOf(&i8).Elem(), wire: encodeDecoderFixture(t, int64(500))},
		{name: "i8-err", dst: reflect.ValueOf(&i8).Elem(), wire: []byte{0xc1}},
		{name: "f32-ok", dst: reflect.ValueOf(&f32).Elem(), wire: encodeDecoderFixture(t, float32(1.5)), ok: true},
		{name: "bytes-ok", dst: reflect.ValueOf(&in.By).Elem(), wire: encodeDecoderFixture(t, []byte("ok")), ok: true},
	} {
		d = newFixtureDecoder(tc.wire)
		err = d.decodePlanned(tc.dst, loadReflectionPlan(tc.dst.Type()), 0)
		if tc.ok && err != nil {
			t.Fatalf("decodePlanned(%s) = %v", tc.name, err)
		}

		if !tc.ok && err == nil {
			t.Fatalf("decodePlanned(%s) expected error", tc.name)
		}
	}
}

func testDecoderSingleDynamicElement(t *testing.T) {
	var (
		f32b [4]byte
		f64b [8]byte
	)

	binary.BigEndian.PutUint32(f32b[:], math.Float32bits(1.5))
	binary.BigEndian.PutUint64(f64b[:], math.Float64bits(2.5))
	var items = [][]byte{
		{0xc0},
		{0x07},
		{0xe5},
		{0xc2},
		{0xc3},
		{0xa0},
		appendSafetyString(nil, "hi"),
		appendSafetyString(nil, strings.Repeat("a", 40)),
		appendSafetyString(nil, strings.Repeat("b", 300)),
		{0xcc, 0xc8},
		{0xcd, 0x02, 0x00},
		{0xce, 0x00, 0x01, 0x00, 0x00},
		{0xcf, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00},
		{0xd0, 0xfe},
		{0xd1, 0xff, 0x00},
		{0xd2, 0xff, 0xff, 0x00, 0x00},
		{0xd3, 0xff, 0xff, 0xff, 0xff, 0x00, 0x00, 0x00, 0x00},
		append([]byte{0xca}, f32b[:]...),
		append([]byte{0xcb}, f64b[:]...),
		{0xc4, 0x02, 0xde, 0xad},
		{0x91, 0x01},
		{0x81, 0xa1, 'k', 0x01},
	}

	for _, raw := range items {
		var wire = append([]byte{0x91}, raw...)
		for _, mode := range []string{"buffer", "reader", "generic"} {
			var (
				out []any
				dec *Decoder
			)

			switch mode {
			case "buffer":
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), wire...)))
			case "reader":
				dec = NewDecoder(bytes.NewReader(wire))
			default:
				dec = NewDecoder(&decoderTestReader{data: wire, maxRead: 2})
			}

			if err := dec.Decode(&out); err != nil || len(out) != 1 {
				t.Fatalf("single []any %s %x = (%+v, %v)", mode, raw[0], out, err)
			}
		}
	}

	// Multi-element []any with nested containers and str16/outlier across buffer/reader/generic.
	var multi = []byte{0x96}
	multi = append(multi, 0xa0)
	multi = append(multi, appendSafetyString(nil, strings.Repeat("O", stringSlabMaxItem+10))...)
	multi = append(multi, 0xc0)
	multi = append(multi, 0x91, 0x02)
	multi = append(multi, 0x81, 0xa1, 'x', 0x03)
	multi = append(multi, 0xc4, 0x01, 0xaa)
	for _, mode := range []string{"buffer", "reader", "generic"} {
		var (
			out []any
			dec *Decoder
		)

		switch mode {
		case "buffer":
			dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), multi...)))
		case "reader":
			dec = NewDecoder(bytes.NewReader(multi))
		default:
			dec = NewDecoder(&decoderTestReader{data: multi, maxRead: 3})
		}

		if err := dec.Decode(&out); err != nil || len(out) != 6 {
			t.Fatalf("multi []any %s = (len %d, %v)", mode, len(out), err)
		}
	}
}

func testDecoderContainerErrors(t *testing.T) {
	// Nil/empty/wrong-type/overflow/truncation on concrete slices via generic reader.
	var (
		si   []int
		si64 []int64
		su64 []uint64
		sf64 []float64
		sb   []bool
		ss   []string
	)

	for _, tc := range []struct {
		name string
		wire []byte
		dst  any
		ok   bool
	}{
		{name: "si-nil", wire: []byte{0xc0}, dst: &si, ok: true},
		{name: "si-empty", wire: []byte{0x90}, dst: &si, ok: true},
		{name: "si-bad-hdr", wire: []byte{0x01}, dst: &si},
		{name: "si-bad-elem", wire: []byte{0x91, 0xa1, 'a'}, dst: &si},
		{name: "si-trunc", wire: []byte{0x92, 0x01}, dst: &si},
		{name: "si-ok-wide", wire: []byte{0x93, 0xd0, 0xfe, 0xd2, 0x00, 0x01, 0x00, 0x00, 0xce, 0x00, 0x01, 0x00, 0x00}, dst: &si, ok: true},
		{name: "si64-nil", wire: []byte{0xc0}, dst: &si64, ok: true},
		{name: "si64-bad-hdr", wire: []byte{0x01}, dst: &si64},
		{name: "si64-bad-elem", wire: []byte{0x91, 0xc3}, dst: &si64},
		{name: "su64-nil", wire: []byte{0xc0}, dst: &su64, ok: true},
		{name: "su64-empty", wire: []byte{0x90}, dst: &su64, ok: true},
		{name: "su64-bad-hdr", wire: []byte{0x01}, dst: &su64},
		{name: "su64-bad-elem", wire: []byte{0x91, 0xff}, dst: &su64},
		{name: "sf64-nil", wire: []byte{0xc0}, dst: &sf64, ok: true},
		{name: "sf64-empty", wire: []byte{0x90}, dst: &sf64, ok: true},
		{name: "sf64-bad-hdr", wire: []byte{0x01}, dst: &sf64},
		{name: "sf64-bad-elem", wire: []byte{0x91, 0xc3}, dst: &sf64},
		{name: "sb-nil", wire: []byte{0xc0}, dst: &sb, ok: true},
		{name: "sb-empty", wire: []byte{0x90}, dst: &sb, ok: true},
		{name: "sb-bad-hdr", wire: []byte{0x01}, dst: &sb},
		{name: "sb-bad-elem", wire: []byte{0x91, 0x01}, dst: &sb},
		{name: "ss-nil", wire: []byte{0xc0}, dst: &ss, ok: true},
		{name: "ss-bad-hdr", wire: []byte{0x01}, dst: &ss},
		{name: "ss-bad-elem", wire: []byte{0x91, 0x01}, dst: &ss},
	} {
		var err = NewDecoder(&decoderTestReader{data: tc.wire, maxRead: 2}).Decode(tc.dst)
		if tc.ok && err != nil {
			t.Fatalf("slice %s = %v", tc.name, err)
		}

		if !tc.ok && err == nil {
			t.Fatalf("slice %s expected error", tc.name)
		}
	}

	// Multi-element []int, []uint64, []float64, []bool on generic reader with varied widths.
	var (
		gsi = []int{0, -1, 127, -128, 32767, -32768, 1 << 20, -1 << 20, math.MaxInt}
		gsu = []uint64{0, 127, 200, 40000, 1 << 24, 1 << 40}
		gsf = []float64{0, 1.5, -2.5, 3.25}
		gsb = []bool{true, false, true, false}
	)

	for _, v := range []any{&gsi, &gsu, &gsf, &gsb} {
		var w = encodeDecoderFixture(t, v)
		if err := NewDecoder(&decoderTestReader{data: w, maxRead: 2}).Decode(v); err != nil {
			t.Fatalf("generic slice %T = %v", v, err)
		}
	}

	// Concrete container types with nil/type error hit decodeConcrete fallback lines.
	var (
		mss  map[string]string
		msi  map[string]int
		msi6 map[string]int64
		msu6 map[string]uint64
		msf6 map[string]float64
		msb  map[string]bool
		msa  map[string]any
		maa  map[any]any
	)

	for _, dst := range []any{
		&si, &si64, &su64, &sf64, &sb, &ss,
		&mss, &msi, &msi6, &msu6, &msf6, &msb, &msa, &maa,
	} {
		if err := NewDecoder(bytes.NewReader([]byte{0xc0})).Decode(dst); err != nil {
			t.Fatalf("nil into %T = %v", dst, err)
		}
	}

	// Fixed array element errors across every scalar element kind.
	var (
		ab   [2]bool
		ai   [2]int
		ai64 [2]int64
		au   [2]uint
		au64 [2]uint64
		af32 [2]float32
		af64 [2]float64
		as   [2]string
		au8  [2]uint8
		ai8  [2]int8
	)

	for _, tc := range []struct {
		name string
		wire []byte
		dst  any
	}{
		{name: "ab", wire: []byte{0x92, 0x01, 0xc3}, dst: &ab},
		{name: "ai", wire: []byte{0x92, 0xc3, 0x01}, dst: &ai},
		{name: "ai64", wire: []byte{0x92, 0xc3, 0x01}, dst: &ai64},
		{name: "au", wire: []byte{0x92, 0xff, 0x01}, dst: &au},
		{name: "au64", wire: []byte{0x92, 0xff, 0x01}, dst: &au64},
		{name: "af32", wire: []byte{0x92, 0xc3, 0x01}, dst: &af32},
		{name: "af64", wire: []byte{0x92, 0xc3, 0x01}, dst: &af64},
		{name: "as", wire: []byte{0x92, 0x01, 0xa1, 'a'}, dst: &as},
		{name: "au8-ovf", wire: encodeDecoderFixture(t, []uint64{300, 1}), dst: &au8},
		{name: "ai8-ovf", wire: encodeDecoderFixture(t, []int64{300, 1}), dst: &ai8},
		{name: "hdr-err", wire: []byte{0x01}, dst: &ab},
	} {
		if err := NewDecoder(bytes.NewReader(tc.wire)).Decode(tc.dst); err == nil {
			t.Fatalf("fixed array %s expected error", tc.name)
		}
	}

	// Map and slice depth/visit limits.
	var d = newFixtureDecoder([]byte{0x91, 0x01})
	if _, _, err := d.decodeSliceHeader(maximumReflectionDepth-1, true); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("decodeSliceHeader max depth = %v", err)
	}

	d = newFixtureDecoder([]byte{0x81, 0xa1, 'a', 0x01})
	if _, _, err := d.decodeMapHeader(maximumReflectionDepth-1, true); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("decodeMapHeader max depth = %v", err)
	}

	// decodePointerFast nil and decodeInterface error.
	var ip *int
	d = newFixtureDecoder([]byte{0xc0})
	if err := d.decodePointerFast(loadReflectionPlan(reflect.TypeFor[*int]()), reflect.ValueOf(&ip).Elem(), 0); err != nil {
		t.Fatalf("decodePointerFast nil = %v", err)
	}

	var iface any
	d = newFixtureDecoder([]byte{0xc1})
	if err := d.decodeInterface(nil, reflect.ValueOf(&iface).Elem(), 0xc1, 0); err == nil {
		t.Fatal("decodeInterface expected error")
	}
}

func testDecoderStringSliceFields(t *testing.T) {
	type doc struct {
		Tags []string
		Name string
	}

	var (
		bigOut = strings.Repeat("O", stringSlabMaxItem+16)
		str8   = strings.Repeat("a", 40)
		str16  = strings.Repeat("b", 300)
		good   = doc{
			Tags: []string{"", "x", str8, str16, bigOut, "end"},
			Name: "ok",
		}
		goodWire = encodeDecoderFixture(t, &good)
		badElem  = appendSafetyMapHeader(nil, 1)
	)

	badElem = appendSafetyString(badElem, "Tags")
	badElem = append(badElem, 0x92, 0xa1, 'a', 0x01)
	var badKeyWire = appendSafetyMapHeader(nil, 2)
	badKeyWire = appendSafetyString(badKeyWire, "Tags")
	badKeyWire = append(badKeyWire, 0x92, 0xa1, 'a', 0xa1, 'b')
	badKeyWire = append(badKeyWire, 0x01, 0x02)
	var badHdr = appendSafetyMapHeader(nil, 1)
	badHdr = appendSafetyString(badHdr, "Tags")
	badHdr = append(badHdr, 0x01)

	for _, mode := range []string{"buffer", "reader", "generic"} {
		var newDec = func(wire []byte) (out *Decoder) {
			switch mode {
			case "buffer":
				return NewDecoder(bytes.NewBuffer(append([]byte(nil), wire...)))
			case "reader":
				return NewDecoder(bytes.NewReader(wire))
			default:
				return NewDecoder(&decoderTestReader{data: wire, maxRead: 3})
			}
		}

		var out doc
		if err := newDec(goodWire).Decode(&out); err != nil || !reflect.DeepEqual(out, good) {
			t.Fatalf("doc %s good = (%+v, %v)", mode, out, err)
		}

		for _, bad := range [][]byte{badElem, badHdr} {
			if err := newDec(bad).Decode(&out); err == nil {
				t.Fatalf("doc %s expected error", mode)
			}
		}

		// Truncated []string inside struct at every cut point.
		for cut := 1; cut < len(goodWire); cut += 19 {
			_ = newDec(goodWire[:cut]).Decode(&out)
		}

		_ = newDec(badKeyWire).Decode(&out)
	}

	// Batched map[string]any errors and truncation across buffer, reader, and generic.
	var mapWire = appendSafetyMapHeader(nil, 4)
	mapWire = appendSafetyString(mapWire, "")
	mapWire = append(mapWire, 0x01)
	mapWire = appendSafetyString(mapWire, bigOut)
	mapWire = appendSafetyString(mapWire, "")
	mapWire = appendSafetyString(mapWire, str8)
	mapWire = appendSafetyString(mapWire, str16)
	mapWire = appendSafetyString(mapWire, "z")
	mapWire = append(mapWire, 0xc0)
	var badMapKey = appendSafetyMapHeader(nil, 3)
	badMapKey = append(badMapKey, 0x01, 0x02, 0xa1, 'a', 0x03, 0xa1, 'b', 0x04)
	var badMapVal = appendSafetyMapHeader(nil, 3)
	badMapVal = append(badMapVal, 0xa1, 'a', 0xc1, 0xa1, 'b', 0x03, 0xa1, 'c', 0x04)

	for _, mode := range []string{"buffer", "reader", "generic"} {
		var newDec = func(wire []byte) (out *Decoder) {
			switch mode {
			case "buffer":
				return NewDecoder(bytes.NewBuffer(append([]byte(nil), wire...)))
			case "reader":
				return NewDecoder(bytes.NewReader(wire))
			default:
				return NewDecoder(&decoderTestReader{data: wire, maxRead: 2})
			}
		}

		var m map[string]any
		if err := newDec(mapWire).Decode(&m); err != nil || len(m) != 4 {
			t.Fatalf("map[string]any %s = (len %d, %v)", mode, len(m), err)
		}

		if err := newDec(badMapKey).Decode(&m); err == nil {
			t.Fatalf("map[string]any %s badMapKey expected err", mode)
		}

		if err := newDec(badMapVal).Decode(&m); err == nil {
			t.Fatalf("map[string]any %s badMapVal expected err", mode)
		}

		for cut := 1; cut < len(mapWire); cut += 17 {
			_ = newDec(mapWire[:cut]).Decode(&m)
		}
	}
}

func TestDecoderCoverageEdgesPass2(t *testing.T) {
	t.Run("decodeConcrete scalar error branches and direct scalar errors", testDecoderScalarErrors)
	t.Run("slab flush mid-entry, str8 empty, and limits on []any and map[string]any", testDecoderMidEntrySlabFlush)
	t.Run("fixed arrays, generic slice/map, and struct cursor slab edges", testDecoderArrayAndContainerEdges)
}

func testDecoderScalarErrors(t *testing.T) {
	var (
		iv  int
		i8  int8
		i16 int16
		i32 int32
		uv  uint
		u8  uint8
		u16 uint16
		u32 uint32
		up  uintptr
		f32 float32
		f64 float64
		bl  bool
		str string
		by  []byte
		ip  *int
		maa map[any]any
		msf map[string]float64
	)

	for _, dst := range []any{
		&iv, &i8, &i16, &i32, &uv, &u8, &u16, &u32, &up, &f32, &f64, &bl, &str, &by, &ip, &maa,
	} {
		if err := NewDecoder(bytes.NewReader([]byte{0xc1})).Decode(dst); err == nil {
			t.Fatalf("expected error decoding 0xc1 into %T", dst)
		}
	}

	// Direct error/overflow branches on decodeBool/String/Int/Uint/Float/Bytes/PointerFast/Interface.
	var d reflectedDecoder
	for _, tc := range []struct {
		name string
		run  func() error
	}{
		{name: "decodeBool", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc1})
			return d.decodeBool(nil, reflect.ValueOf(&bl).Elem(), 0xc1, 0)
		}},
		{name: "decodeString", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc1})
			return d.decodeString(nil, reflect.ValueOf(&str).Elem(), 0xc1, 0)
		}},
		{name: "decodeInt-err", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc1})
			return d.decodeInt(nil, reflect.ValueOf(&i8).Elem(), 0xc1, 0)
		}},
		{name: "decodeInt-ovf", run: func() (callErr error) {
			d = newFixtureDecoder(encodeDecoderFixture(t, int64(500)))
			return d.decodeInt(nil, reflect.ValueOf(&i8).Elem(), 0xd1, 0)
		}},
		{name: "decodeUint-err", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc1})
			return d.decodeUint(nil, reflect.ValueOf(&u8).Elem(), 0xc1, 0)
		}},
		{name: "decodeUint-ovf", run: func() (callErr error) {
			d = newFixtureDecoder(encodeDecoderFixture(t, uint64(500)))
			return d.decodeUint(nil, reflect.ValueOf(&u8).Elem(), 0xcd, 0)
		}},
		{name: "decodeFloat-err", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc1})
			return d.decodeFloat(nil, reflect.ValueOf(&f64).Elem(), 0xc1, 0)
		}},
		{name: "decodeBytes-err", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc1})
			return d.decodeBytes(nil, reflect.ValueOf(&by).Elem(), 0xc1, 0)
		}},
		{name: "decodePointerFast-eof", run: func() (callErr error) {
			d = newFixtureDecoder(nil)
			return d.decodePointerFast(loadReflectionPlan(reflect.TypeFor[*int]()), reflect.ValueOf(&ip).Elem(), 0)
		}},
		{name: "decodeMapAnyAny-eof", run: func() (callErr error) {
			d = newFixtureDecoder(nil)
			return d.decodeMapAnyAny(&maa, 0)
		}},
		{name: "decodeMapAnyAnyBody-err", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc1})
			return d.decodeMapAnyAnyBody(&maa, 0)
		}},
		{name: "decodePlanned-limit", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0x01})
			d.remainingVisits = 0
			return d.decodePlanned(reflect.ValueOf(&iv).Elem(), loadReflectionPlan(reflect.TypeFor[int]()), 0)
		}},
		{name: "decodeAny-limit", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0x01})
			d.remainingVisits = 0
			var _, err = d.decodeAny(0)
			return err
		}},
		{name: "decodeGeneric-nil-err", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc0})
			d.reader.state.err = ErrInvalidFormat
			return d.decodeGeneric(loadReflectionPlan(reflect.TypeFor[*int]()), reflect.ValueOf(&ip).Elem(), 0)
		}},
		{name: "decodeAnySliceGeneric-err", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc0})
			d.reader.state.err = ErrInvalidFormat
			var sa []any
			return d.decodeAnySliceGeneric(&sa, 0)
		}},
		{name: "decodeMapAnyAny-nil-err", run: func() (callErr error) {
			d = newFixtureDecoder([]byte{0xc0})
			d.reader.state.err = ErrInvalidFormat
			return d.decodeMapAnyAny(&maa, 0)
		}},
	} {
		if err := tc.run(); err == nil {
			t.Fatalf("%s expected error", tc.name)
		}
	}

	// Named float32 hits setFloat32Value reflect conversion path.
	type namedF32 float32
	var nf namedF32
	setFloat32Value(reflect.ValueOf(&nf).Elem(), 2.5)
	if nf != 2.5 {
		t.Fatalf("namedF32 = %v, want 2.5", nf)
	}

	// decodeMapStringInt/Float64 with > 1 entry and EOF/error on bad map.
	var (
		_   = msf
		dec = NewDecoder(bytes.NewReader([]byte{0x82, 0xa1, 'a', 0x01}))
		msi map[string]int
	)

	if err := dec.Decode(&msi); err == nil {
		t.Fatal("expected truncation error")
	}

	// Reused non-nil concrete slices with empty array 0x90.
	var (
		rInt = []int{1, 2}
		rI64 = []int64{1, 2}
		rU64 = []uint64{1, 2}
		rF64 = []float64{1.5}
		rB   = []bool{true}
	)

	for _, dst := range []any{&rInt, &rI64, &rU64, &rF64, &rB} {
		if err := NewDecoder(&decoderTestReader{data: []byte{0x90}, maxRead: 1}).Decode(dst); err != nil {
			t.Fatalf("empty reuse %T = %v", dst, err)
		}
	}

	// Large concrete slices (> maxInitialSliceCap) on generic io.Reader hit chunked append path.
	var (
		n    = maxInitialSliceCap + 32
		lInt = make([]int, n)
		lU64 = make([]uint64, n)
		lF64 = make([]float64, n)
		lB   = make([]bool, n)
	)

	for index := 0; index < n; index++ {
		lInt[index] = index - 50
		lU64[index] = uint64(index)
		lF64[index] = float64(index) * 0.25
		lB[index] = index%2 == 0
	}

	for _, tc := range []struct {
		name string
		in   any
		dst  any
	}{
		{name: "lInt", in: lInt, dst: &rInt},
		{name: "lU64", in: lU64, dst: &rU64},
		{name: "lF64", in: lF64, dst: &rF64},
		{name: "lB", in: lB, dst: &rB},
	} {
		var w = encodeDecoderFixture(t, tc.in)
		if err := NewDecoder(&decoderTestReader{data: w, maxRead: 64}).Decode(tc.dst); err != nil {
			t.Fatalf("large generic %s = %v", tc.name, err)
		}

		// Truncated large slice hits loop error return.
		if err := NewDecoder(&decoderTestReader{data: w[:len(w)-2], maxRead: 64}).Decode(tc.dst); err == nil {
			t.Fatalf("truncated large generic %s expected error", tc.name)
		}
	}
}

func testDecoderMidEntrySlabFlush(t *testing.T) {
	var (
		s200   = strings.Repeat("m", 200)
		s300   = strings.Repeat("w", 300)
		empty8 = []byte{0xd9, 0x00}
	)

	// []any with > stringMapSlabBatch str8/str16 strings + str8 empty string hits slab flush & refill.
	var arr = []byte{0xdc, 0x00, 40}
	arr = append(arr, empty8...)
	for index := 1; index < 40; index++ {
		if index%2 == 0 {
			arr = appendSafetyString(arr, s200)
		} else {
			arr = appendSafetyString(arr, s300)
		}
	}

	for _, mode := range []string{"buffer", "reader", "generic"} {
		var (
			out []any
			dec *Decoder
		)

		switch mode {
		case "buffer":
			dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), arr...)))
		case "reader":
			dec = NewDecoder(bytes.NewReader(arr))
		default:
			dec = NewDecoder(&decoderTestReader{data: arr, maxRead: 13})
		}

		if err := dec.Decode(&out); err != nil || len(out) != 40 {
			t.Fatalf("slab []any %s = (len %d, %v)", mode, len(out), err)
		}
	}

	// map[string]any with many 200-300 B keys & values + str8 empty value triggers mid-entry slab flush on all 3 backends.
	var mwire = appendSafetyMapHeader(nil, 40)
	mwire = appendSafetyString(mwire, "e8")
	mwire = append(mwire, empty8...)
	for index := 1; index < 40; index++ {
		var k = fmt.Sprintf("k%02d-%s", index, s200)
		mwire = appendSafetyString(mwire, k)
		if index%3 == 0 {
			mwire = appendSafetyString(mwire, s300)
		} else if index%3 == 1 {
			mwire = appendSafetyString(mwire, s200)
		} else {
			mwire = appendSafetyString(mwire, "")
		}
	}

	for _, mode := range []string{"buffer", "reader", "generic"} {
		var (
			out map[string]any
			dec *Decoder
		)

		switch mode {
		case "buffer":
			dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), mwire...)))
		case "reader":
			dec = NewDecoder(bytes.NewReader(mwire))
		default:
			dec = NewDecoder(&decoderTestReader{data: mwire, maxRead: 17})
		}

		if err := dec.Decode(&out); err != nil || len(out) != 40 {
			t.Fatalf("slab map[string]any %s = (len %d, %v)", mode, len(out), err)
		}
	}

	// Single-entry map[string]any with str8 key across all 3 backends.
	var s1 = appendSafetyMapHeader(nil, 1)
	s1 = appendSafetyString(s1, s200)
	s1 = append(s1, 0x05)
	for _, mode := range []string{"buffer", "reader", "generic"} {
		var (
			out map[string]any
			dec *Decoder
		)

		switch mode {
		case "buffer":
			dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), s1...)))
		case "reader":
			dec = NewDecoder(bytes.NewReader(s1))
		default:
			dec = NewDecoder(&decoderTestReader{data: s1, maxRead: 5})
		}

		if err := dec.Decode(&out); err != nil || len(out) != 1 {
			t.Fatalf("single str8 map %s = %v", mode, err)
		}

		// Limit check on remainingVisits == 0 for single & batched maps.
		var dr = reflectedDecoder{
			reader:          *NewReader(bytes.NewBuffer(append([]byte(nil), s1...))),
			remainingVisits: 0,
		}
		if mode == "reader" {
			dr.reader.Reset(bytes.NewReader(s1))
		} else if mode == "generic" {
			dr.reader.Reset(&decoderTestReader{data: s1, maxRead: 5})
		}

		if err := dr.decodeMapStringAny(&out, 0); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("single limit %s = %v", mode, err)
		}
	}

	// MaxPayloadBytes hit inside decodeMapStringAnyGenericBatched.
	var bigValMap = appendSafetyMapHeader(nil, 2)
	bigValMap = appendSafetyString(bigValMap, "a")
	bigValMap = appendSafetyString(bigValMap, strings.Repeat("x", 60))
	bigValMap = appendSafetyString(bigValMap, "b")
	bigValMap = append(bigValMap, 0x01)
	var gdec = NewDecoder(&decoderTestReader{data: bigValMap, maxRead: 5})
	if err := gdec.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 16}); err != nil {
		t.Fatal(err)
	}

	var mout map[string]any
	if err := gdec.Decode(&mout); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("MaxPayloadBytes batched map = %v", err)
	}

	// Direct flushStringMapAnySlabWithKey empty-slab branch.
	var dst = make(map[string]any)
	if key := flushStringMapAnySlabWithKey(dst, nil, []uint16{0}, []uint16{0}, []any{7}, 1, 0); key != "" || dst[""] != 7 {
		t.Fatalf("flushStringMapAnySlabWithKey empty = (%q, %+v)", key, dst)
	}
}

func testDecoderArrayAndContainerEdges(t *testing.T) {
	// Empty fixed array [0]int, visit limit, and depth limit.
	var emptyArr [0]int
	if err := NewDecoder(bytes.NewReader([]byte{0x90})).Decode(&emptyArr); err != nil {
		t.Fatalf("emptyArr = %v", err)
	}

	var d = newFixtureDecoder([]byte{0x92, 0x01, 0x02})
	d.remainingVisits = 1
	var arr2 [2]int
	if err := d.decodeFixedArray(reflect.ValueOf(&arr2).Elem(), loadReflectionPlan(reflect.TypeFor[int]()), 0); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("decodeFixedArray visits = %v", err)
	}

	d = newFixtureDecoder([]byte{0x92, 0x01, 0x02})
	if err := d.decodeFixedArray(reflect.ValueOf(&arr2).Elem(), loadReflectionPlan(reflect.TypeFor[int]()), maximumReflectionDepth-1); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("decodeFixedArray depth = %v", err)
	}

	// decodeArray dispatching to fixed array and empty non-concrete slice.
	d = newFixtureDecoder([]byte{0x92, 0x01, 0x02})
	if err := d.decodeArray(loadReflectionPlan(reflect.TypeFor[[2]int]()), reflect.ValueOf(&arr2).Elem(), 0x92, 0); err != nil {
		t.Fatalf("decodeArray fixed = %v", err)
	}

	type rec struct{ X int }
	var recs []rec
	d = newFixtureDecoder([]byte{0x90})
	if err := d.decodeArray(loadReflectionPlan(reflect.TypeFor[[]rec]()), reflect.ValueOf(&recs).Elem(), 0x90, 0); err != nil || len(recs) != 0 {
		t.Fatalf("decodeArray empty slice = (%+v, %v)", recs, err)
	}

	// decodeMap non-comparable key error, header error, and visit limit.
	var mAnyInt map[any]int
	if err := NewDecoder(bytes.NewReader([]byte{0x81, 0x91, 0x01, 0x02})).Decode(&mAnyInt); !errors.Is(err, ErrTypeMismatch) {
		t.Fatalf("non-comparable map key = %v", err)
	}

	if err := NewDecoder(bytes.NewReader([]byte{0x01})).Decode(&mAnyInt); !errors.Is(err, ErrTypeMismatch) {
		t.Fatalf("map header err = %v", err)
	}

	d = newFixtureDecoder([]byte{0x81, 0xa1, 'a', 0x01})
	d.remainingVisits = 1
	if err := d.decodeMap(loadReflectionPlan(reflect.TypeFor[map[any]int]()), reflect.ValueOf(&mAnyInt).Elem(), 0x81, 0); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("decodeMap visits = %v", err)
	}

	// Struct cursor with many long []string items (> slab), empty str8, out-of-order, unknown, and errors.
	type richDoc struct {
		Tags []string
		Pad  string
		Num  int64
	}

	var bigTags = make([]string, 30)
	for index := range bigTags {
		switch index % 3 {
		case 0:
			bigTags[index] = ""
		case 1:
			bigTags[index] = strings.Repeat("s", 180)
		default:
			bigTags[index] = strings.Repeat("L", 300)
		}
	}

	var wire = encodeDecoderFixture(t, map[string]any{
		"Unknown": strings.Repeat("u", 300),
		"Tags":    bigTags,
		"Pad":     strings.Repeat("p", 300),
		"Num":     int64(-1 << 40),
	})
	for _, mode := range []string{"buffer", "reader", "generic"} {
		var (
			out richDoc
			dec *Decoder
		)

		switch mode {
		case "buffer":
			dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), wire...)))
		case "reader":
			dec = NewDecoder(bytes.NewReader(wire))
		default:
			dec = NewDecoder(&decoderTestReader{data: wire, maxRead: 11})
		}

		if err := dec.Decode(&out); err != nil || len(out.Tags) != 30 {
			t.Fatalf("richDoc %s = (tags %d, %v)", mode, len(out.Tags), err)
		}
	}

	// Struct cursor error paths: bad key, bad header, and depth/visit limits on buffer and reader.
	var badStructs = [][]byte{
		{0x01},
		{0x81, 0x01, 0x02},
		{0x81, 0xa4, 'T', 'a', 'g', 's', 0x91, 0x01},
		{0x81, 0xa7, 'U', 'n', 'k', 'n', 'o', 'w', 'n', 0xc1},
	}
	for _, mode := range []string{"buffer", "reader"} {
		for _, bw := range badStructs {
			var (
				out richDoc
				dec *Decoder
			)

			if mode == "buffer" {
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), bw...)))
			} else {
				dec = NewDecoder(bytes.NewReader(bw))
			}

			if err := dec.Decode(&out); err == nil {
				t.Fatalf("richDoc %s bad %x expected error", mode, bw[0])
			}
		}
	}

	// decodeStruct non-cursor visit exhaustion inside loop and child plan error checks.
	type nested struct{ A int }
	type withNested struct {
		N nested
		B []byte
	}

	var wnWire = encodeDecoderFixture(t, map[string]any{"N": map[string]any{"A": 1}, "B": []byte("x")})
	for _, visits := range []uint64{2, 3, 4} {
		var dr = newFixtureDecoder(wnWire)
		dr.remainingVisits = visits
		if tg, err := dr.reader.peekTag(); err == nil {
			dr.reader.state.hasTag = true
			dr.reader.state.tag = tg
		}

		var (
			wn withNested
			p  = loadReflectionPlan(reflect.TypeFor[withNested]())
		)

		_ = dr.decodeStruct(reflect.ValueOf(&wn).Elem(), p.fields, p.fieldsByName, 0)
	}
}

func TestDecoderCoverageEdgesPass3(t *testing.T) {
	t.Run("slab batch wrap and empty str16 across []any and map[string]any", testDecoderSlabBatchWrap)
	t.Run("struct cursor error, limit, and []string slab edges across all 3 backends", testDecoderCursorLimits)
}

func testDecoderSlabBatchWrap(t *testing.T) {
	// Force pending == len(ends) with short fixstr/str8 AND empty str16 (0xda 0x00 0x00).
	var (
		count   = stringSlabBatch*2 + 8
		arrFix  = []byte{0xdc, byte(count >> 8), byte(count)}
		arrS8   = []byte{0xdc, byte(count >> 8), byte(count)}
		empty16 = []byte{0xda, 0x00, 0x00}
		s40     = strings.Repeat("s", 40)
		s400    = strings.Repeat("L", 400)
	)

	arrFix = append(arrFix, empty16...)
	arrS8 = append(arrS8, empty16...)
	for index := 1; index < count; index++ {
		arrFix = appendSafetyString(arrFix, "ab")
		if index%2 == 0 {
			arrS8 = appendSafetyString(arrS8, s40)
		} else {
			arrS8 = appendSafetyString(arrS8, s400)
		}
	}

	// Also build exact slab-boundary []any where fixstr and str8 trigger mid-loop flush.
	var (
		fill       = stringSlabSize - 10
		arrWrapFix = []byte{0xdc, 0x00, 0x04}
	)

	for fill > 400 {
		arrWrapFix = appendSafetyString(arrWrapFix, s400)
		fill -= 400
		arrWrapFix[2]++
	}

	arrWrapFix[2] -= 1
	arrWrapFix = appendSafetyString(arrWrapFix, strings.Repeat("f", fill-1))
	arrWrapFix = appendSafetyString(arrWrapFix, "overflow-fixstr!")
	arrWrapFix = appendSafetyString(arrWrapFix, s40)
	arrWrapFix = appendSafetyString(arrWrapFix, s400)
	arrWrapFix[2] = byte(bytes.Count(arrWrapFix, nil)) // dummy replaced below
	var (
		arrWrapCount uint16
		cur          = 3
	)

	for cur < len(arrWrapFix) {
		var tg = arrWrapFix[cur]
		if tg >= 0xa0 && tg <= 0xbf {
			cur += 1 + int(tg&0x1f)
		} else if tg == 0xd9 {
			cur += 2 + int(arrWrapFix[cur+1])
		} else if tg == 0xda {
			cur += 3 + int(binary.BigEndian.Uint16(arrWrapFix[cur+1:cur+3]))
		}

		arrWrapCount++
	}

	binary.BigEndian.PutUint16(arrWrapFix[1:3], arrWrapCount)

	for _, wire := range [][]byte{arrFix, arrS8, arrWrapFix} {
		for _, mode := range []string{"buffer", "reader", "generic"} {
			var (
				out []any
				dec *Decoder
			)

			switch mode {
			case "buffer":
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), wire...)))
			case "reader":
				dec = NewDecoder(bytes.NewReader(wire))
			default:
				dec = NewDecoder(&decoderTestReader{data: wire, maxRead: 29})
			}

			if err := dec.Decode(&out); err != nil {
				t.Fatalf("slab wrap []any %s = %v", mode, err)
			}
		}
	}

	// Force pending == len(keyEnds) in map[string]any with > stringMapSlabBatch short entries
	// and exact slab-wrap before fixstr / str8 / str16 values.
	var (
		mCount = stringMapSlabBatch*2 + 6
		mShort = appendSafetyMapHeader(nil, uint32(mCount))
	)

	mShort = appendSafetyString(mShort, "e16")
	mShort = append(mShort, empty16...)
	for index := 1; index < mCount; index++ {
		mShort = appendSafetyString(mShort, fmt.Sprintf("k%03d", index))
		mShort = appendSafetyString(mShort, "v")
	}

	var mLong = appendSafetyMapHeader(nil, 40)
	for index := 0; index < 40; index++ {
		var k = fmt.Sprintf("k%02d", index)
		mLong = appendSafetyString(mLong, k)
		switch index % 4 {
		case 0:
			mLong = appendSafetyString(mLong, strings.Repeat("a", 15))
		case 1:
			mLong = appendSafetyString(mLong, strings.Repeat("b", 120))
		case 2:
			mLong = appendSafetyString(mLong, strings.Repeat("c", 350))
		default:
			mLong = appendSafetyString(mLong, strings.Repeat("d", 490))
		}
	}

	for _, wire := range [][]byte{mShort, mLong} {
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
				dec = NewDecoder(&decoderTestReader{data: wire, maxRead: 23})
			}

			if err := dec.Decode(&out); err != nil {
				t.Fatalf("slab wrap map %s = %v", mode, err)
			}
		}
	}

	// Force batched map[string]any remainingVisits == 0 on buffer, reader, generic.
	var two = appendSafetyMapHeader(nil, 2)
	two = appendSafetyString(two, "a")
	two = append(two, 0x01)
	two = appendSafetyString(two, "b")
	two = append(two, 0x02)
	for _, mode := range []string{"buffer", "reader", "generic"} {
		var dr reflectedDecoder
		switch mode {
		case "buffer":
			dr = reflectedDecoder{reader: *NewReader(bytes.NewBuffer(append([]byte(nil), two...))), remainingVisits: 0}
		case "reader":
			dr = reflectedDecoder{reader: *NewReader(bytes.NewReader(two)), remainingVisits: 0}
		default:
			dr = reflectedDecoder{reader: *NewReader(&decoderTestReader{data: two, maxRead: 2}), remainingVisits: 0}
		}

		var out map[string]any
		if err := dr.decodeMapStringAny(&out, 0); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("batched map limit %s = %v", mode, err)
		}
	}

	// Single-entry map[string]any with str16 key on reader hits refillReaderBuf + readStringPayload fallback.
	var s16 = appendSafetyMapHeader(nil, 1)
	s16 = appendSafetyString(s16, strings.Repeat("K", 300))
	s16 = append(s16, 0x07)
	var out1 map[string]any
	if err := NewDecoder(bytes.NewReader(s16)).Decode(&out1); err != nil || len(out1) != 1 {
		t.Fatalf("single str16 reader = %v", err)
	}

	// Large generic map[string]any with MaxPayloadBytes hitting str16 value check.
	var s16Map = appendSafetyMapHeader(nil, 2)
	s16Map = appendSafetyString(s16Map, "a")
	s16Map = appendSafetyString(s16Map, strings.Repeat("X", 300))
	s16Map = appendSafetyString(s16Map, "b")
	s16Map = append(s16Map, 0x01)
	var gd = NewDecoder(&decoderTestReader{data: s16Map, maxRead: 11})
	if err := gd.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 32}); err != nil {
		t.Fatal(err)
	}

	if err := gd.Decode(&out1); !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("str16 MaxPayloadBytes = %v", err)
	}
}

func testDecoderCursorLimits(t *testing.T) {
	type allKinds struct {
		U64  uint64
		I64  int64
		S    string
		B    bool
		F64  float64
		U8   uint8
		I8   int8
		F32  float32
		Tags []string
	}

	var bigTags = make([]string, maxInitialSliceCap+10)
	for index := range bigTags {
		if index%3 == 0 {
			bigTags[index] = ""
		} else if index%3 == 1 {
			bigTags[index] = strings.Repeat("a", 40)
		} else {
			bigTags[index] = strings.Repeat("b", 120)
		}
	}

	// Full valid struct with large []string forces slab wraps & refills.
	var validWire = encodeDecoderFixture(t, map[string]any{
		"U64":  uint64(1 << 40),
		"I64":  int64(-1 << 40),
		"S":    strings.Repeat("s", 300),
		"B":    true,
		"F64":  1.5,
		"U8":   uint8(200),
		"I8":   int8(-42),
		"F32":  float32(2.5),
		"Tags": bigTags,
	})
	for _, mode := range []string{"buffer", "reader", "generic"} {
		var (
			out allKinds
			dec *Decoder
		)

		switch mode {
		case "buffer":
			dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), validWire...)))
		case "reader":
			dec = NewDecoder(bytes.NewReader(validWire))
		default:
			dec = NewDecoder(&decoderTestReader{data: validWire, maxRead: 31})
		}

		if err := dec.Decode(&out); err != nil || len(out.Tags) != len(bigTags) {
			t.Fatalf("allKinds %s = (tags %d, %v)", mode, len(out.Tags), err)
		}
	}

	// Force scalar errors/overflows/unknown-skip/depth-limits on all 3 struct cursors.
	var badCases = [][]byte{
		encodeDecoderFixture(t, map[string]any{"U64": "no"}),
		encodeDecoderFixture(t, map[string]any{"I64": "no"}),
		encodeDecoderFixture(t, map[string]any{"S": 1}),
		encodeDecoderFixture(t, map[string]any{"B": 1}),
		encodeDecoderFixture(t, map[string]any{"F64": "no"}),
		encodeDecoderFixture(t, map[string]any{"U8": 300}),
		encodeDecoderFixture(t, map[string]any{"I8": 300}),
		encodeDecoderFixture(t, map[string]any{"F32": "no"}),
		encodeDecoderFixture(t, map[string]any{"Tags": 1}),
		append(append(appendSafetyMapHeader(nil, 1), appendSafetyString(nil, "Tags")...), 0x91, 0x01),
		append(append(appendSafetyMapHeader(nil, 1), appendSafetyString(nil, "Unknown")...), 0xc1),
	}

	for _, mode := range []string{"buffer", "reader", "generic"} {
		for _, bw := range badCases {
			var (
				out allKinds
				dec *Decoder
			)

			switch mode {
			case "buffer":
				dec = NewDecoder(bytes.NewBuffer(append([]byte(nil), bw...)))
			case "reader":
				dec = NewDecoder(bytes.NewReader(bw))
			default:
				dec = NewDecoder(&decoderTestReader{data: bw, maxRead: 3})
			}

			if err := dec.Decode(&out); err == nil {
				t.Fatalf("allKinds %s expected error on %x", mode, bw)
			}
		}
	}

	// Truncated wide-slice generic loop errors on []int, []uint64, []float64, []bool.
	var (
		badInt = append([]byte{0xdc, 0x01, 0x20}, 0xc3)
		badU64 = append([]byte{0xdc, 0x01, 0x20}, 0xc3)
		badF64 = append([]byte{0xdc, 0x01, 0x20}, 0xc3)
		badB   = append([]byte{0xdc, 0x01, 0x20}, 0x01)
		si     []int
		su64   []uint64
		sf64   []float64
		sb     []bool
	)

	for _, tc := range []struct {
		wire []byte
		dst  any
	}{
		{wire: badInt, dst: &si},
		{wire: badU64, dst: &su64},
		{wire: badF64, dst: &sf64},
		{wire: badB, dst: &sb},
	} {
		if err := NewDecoder(&decoderTestReader{data: tc.wire, maxRead: 2}).Decode(tc.dst); err == nil {
			t.Fatalf("expected error on large bad slice %T", tc.dst)
		}
	}

	// Nested struct with uninitialized child plan / depth error on decodeStruct non-cursor path.
	type inner struct{ A int }
	type outer struct {
		N inner
		B []byte
	}

	var (
		oWire = encodeDecoderFixture(t, map[string]any{"N": map[string]any{"A": 1}, "B": []byte("x")})
		oPlan = loadReflectionPlan(reflect.TypeFor[outer]())
	)

	for _, mode := range []string{"buffer", "reader", "generic"} {
		var dr reflectedDecoder
		switch mode {
		case "buffer":
			dr = reflectedDecoder{reader: *NewReader(bytes.NewBuffer(append([]byte(nil), oWire...))), remainingVisits: 100}
		case "reader":
			dr = reflectedDecoder{reader: *NewReader(bytes.NewReader(oWire)), remainingVisits: 100}
		default:
			dr = reflectedDecoder{reader: *NewReader(&decoderTestReader{data: oWire, maxRead: 3}), remainingVisits: 100}
		}

		var ov outer
		if err := dr.decodeStruct(reflect.ValueOf(&ov).Elem(), oPlan.fields, oPlan.fieldsByName, maximumReflectionDepth-1); !errors.Is(err, ErrLimitExceeded) {
			t.Fatalf("decodeStruct depth %s = %v", mode, err)
		}
	}
}

func newFixtureDecoder(data []byte) (out reflectedDecoder) {
	return reflectedDecoder{reader: *NewReader(bytes.NewReader(data)), remainingVisits: maximumReflectionVisits}
}

func encodeDecoderFixture(t *testing.T, value any) (wire []byte) {
	t.Helper()

	var (
		output bytes.Buffer
		err    = NewEncoder(&output).Encode(value)
	)

	if err != nil {
		t.Fatalf("Encode(%T) = %v", value, err)
	}

	return output.Bytes()
}

func TestDecoderConcreteSliceReuseAndNil(t *testing.T) {
	var (
		int64Wire   = encodeDecoderFixture(t, []int64{-3, 0, 9})
		intWire     = encodeDecoderFixture(t, []int{-2, 4, 8})
		uint64Wire  = encodeDecoderFixture(t, []uint64{1, 2, 3})
		float64Wire = encodeDecoderFixture(t, []float64{1.5, -2.5, 3.25})
		boolWire    = encodeDecoderFixture(t, []bool{true, false, true})
		stringWire  = encodeDecoderFixture(t, []string{"a", "b"})
		anyWire     = encodeDecoderFixture(t, []any{uint64(1), "two"})
		emptyWire   = []byte{0x90}
		nilWire     = []byte{0xc0}
		readers     = decoderReuseReaders()
	)

	for _, rc := range readers {
		t.Run(rc.name, func(t *testing.T) {
			t.Run("[]int64", func(t *testing.T) {
				var (
					backing = make([]int64, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(int64Wire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []int64{-3, 0, 9}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]int", func(t *testing.T) {
				var (
					backing = make([]int, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(intWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []int{-2, 4, 8}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]uint64", func(t *testing.T) {
				var (
					backing = make([]uint64, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(uint64Wire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []uint64{1, 2, 3}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]float64", func(t *testing.T) {
				var (
					backing = make([]float64, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(float64Wire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []float64{1.5, -2.5, 3.25}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]bool", func(t *testing.T) {
				var (
					backing = make([]bool, 5, 8)
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(boolWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if len(dst) != 3 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []bool{true, false, true}) {
					t.Fatalf("got %#v (reused=%v)", dst, len(dst) > 0 && &dst[0] == &backing[0])
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]string tail clear", func(t *testing.T) {
				var (
					backing = []string{"s0", "s1", "s2", "s3", "s4"}
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(stringWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode shrink = %v", err)
				}

				if len(dst) != 2 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []string{"a", "b"}) {
					t.Fatalf("Decode shrink = %#v", dst)
				}

				for index := 2; index < len(backing); index++ {
					if backing[index] != "" {
						t.Fatalf("backing[%d] = %q, want empty", index, backing[index])
					}
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 || cap(dst) != cap(backing) {
					t.Fatalf("Decode empty = %#v (nil=%v len=%d cap=%d)", dst, dst == nil, len(dst), cap(dst))
				}

				for index := 0; index < len(backing); index++ {
					if backing[index] != "" {
						t.Fatalf("after empty, backing[%d] = %q, want empty", index, backing[index])
					}
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("[]any tail clear", func(t *testing.T) {
				var (
					backing = []any{"p0", "p1", "p2", "p3", "p4"}
					dst     = backing
					err     error
				)

				if err = NewDecoder(rc.make(anyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode shrink = %v", err)
				}

				if len(dst) != 2 || &dst[0] != &backing[0] || !reflect.DeepEqual(dst, []any{uint64(1), "two"}) {
					t.Fatalf("Decode shrink = %#v", dst)
				}

				for index := 2; index < len(backing); index++ {
					if backing[index] != nil {
						t.Fatalf("backing[%d] = %#v, want nil", index, backing[index])
					}
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 || cap(dst) != cap(backing) {
					t.Fatalf("Decode empty = %#v (nil=%v len=%d cap=%d)", dst, dst == nil, len(dst), cap(dst))
				}

				for index := 0; index < len(backing); index++ {
					if backing[index] != nil {
						t.Fatalf("after empty, backing[%d] = %#v, want nil", index, backing[index])
					}
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})
		})
	}
}

func TestDecoderConcreteSliceReuseAllocs(t *testing.T) {
	var (
		wire = encodeDecoderFixture(t, []int64{-5, -1, 0, 7, 42, 1024})
		dst  = make([]int64, 0, 16)
	)

	t.Run("bytes.Reader", func(t *testing.T) {
		var (
			input bytes.Reader
			dec   Decoder
		)

		input.Reset(wire)
		dec.reflected.reader.resetWithState(&dec.readerState, &input)
		var allocs = testing.AllocsPerRun(100, func() {
			input.Reset(wire)
			dec.reflected.reader.resetWithState(&dec.readerState, &input)
			if err := dec.Decode(&dst); err != nil {
				t.Fatal(err)
			}
		})

		if allocs != 0 {
			t.Fatalf("allocs = %v, want 0", allocs)
		}
	})

	t.Run("bytes.Buffer", func(t *testing.T) {
		var (
			input bytes.Buffer
			dec   Decoder
		)

		input.Write(wire)
		dec.reflected.reader.resetWithState(&dec.readerState, &input)
		var allocs = testing.AllocsPerRun(100, func() {
			input.Reset()
			input.Write(wire)
			dec.reflected.reader.resetWithState(&dec.readerState, &input)
			if err := dec.Decode(&dst); err != nil {
				t.Fatal(err)
			}
		})

		if allocs != 0 {
			t.Fatalf("allocs = %v, want 0", allocs)
		}
	})
}

func TestDecoderConcreteSliceMidErrors(t *testing.T) {
	var tests = []struct {
		name    string
		wire    []byte
		wantErr error
		decode  func(d *Decoder) error
	}{
		{
			name:    "[]int64 type mismatch",
			wire:    []byte{0x93, 0x01, 0xa1, 'x', 0x03},
			wantErr: ErrTypeMismatch,
			decode: func(d *Decoder) (callErr error) {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]int64 overflow",
			wire:    []byte{0x92, 0x01, 0xcf, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff},
			wantErr: ErrOverflow,
			decode: func(d *Decoder) (callErr error) {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]int64 invalid 0xc1",
			wire:    []byte{0x92, 0x01, 0xc1},
			wantErr: ErrInvalidFormat,
			decode: func(d *Decoder) (callErr error) {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]any invalid 0xc1",
			wire:    []byte{0x92, 0x01, 0xc1},
			wantErr: ErrInvalidFormat,
			decode: func(d *Decoder) (callErr error) {
				var dst []any
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]int64 unsupported 0xd4",
			wire:    []byte{0x92, 0x01, 0xd4, 0x01, 0x02},
			wantErr: ErrUnsupportedType,
			decode: func(d *Decoder) (callErr error) {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]any unsupported 0xd4",
			wire:    []byte{0x92, 0x01, 0xd4, 0x01, 0x02},
			wantErr: ErrUnsupportedType,
			decode: func(d *Decoder) (callErr error) {
				var dst []any
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]int64 truncated",
			wire:    []byte{0x92, 0x01},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) (callErr error) {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "[]string truncated payload",
			wire:    []byte{0x92, 0xa1, 'a', 0xa5, 'x', 'y'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) (callErr error) {
				var dst []string
				return d.Decode(&dst)
			},
		},
	}

	var readers = decoderReuseReaders()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, rc := range readers {
				t.Run(rc.name, func(t *testing.T) {
					var err = tt.decode(NewDecoder(rc.make(tt.wire)))
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("Decode = %v, want %v", err, tt.wantErr)
					}
				})
			}
		})
	}
}

func TestDecoderConcreteMapReuseAndNil(t *testing.T) {
	var (
		int64Wire  = encodeDecoderFixture(t, map[string]int64{"a": 1, "b": -2})
		stringWire = encodeDecoderFixture(t, map[string]string{"x": "one", "y": "two"})
		anyWire    = encodeDecoderFixture(t, map[string]any{"n": int64(5), "s": "ok"})
		anyAnyWire = encodeDecoderFixture(t, map[any]any{"k": uint64(9), uint64(1): "v"})
		emptyWire  = []byte{0x80}
		nilWire    = []byte{0xc0}
		readers    = decoderReuseReaders()
	)

	for _, rc := range readers {
		t.Run(rc.name, func(t *testing.T) {
			t.Run("map[string]int64", func(t *testing.T) {
				var (
					dst = map[string]int64{"stale": 99}
					err error
				)

				if err = NewDecoder(rc.make(int64Wire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if !reflect.DeepEqual(dst, map[string]int64{"a": 1, "b": -2}) {
					t.Fatalf("Decode = %#v", dst)
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 {
					t.Fatalf("Decode empty = %#v", dst)
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("map[string]string", func(t *testing.T) {
				var (
					dst = map[string]string{"stale": "old"}
					err error
				)

				if err = NewDecoder(rc.make(stringWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if !reflect.DeepEqual(dst, map[string]string{"x": "one", "y": "two"}) {
					t.Fatalf("Decode = %#v", dst)
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 {
					t.Fatalf("Decode empty = %#v", dst)
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("map[string]any", func(t *testing.T) {
				var (
					dst = map[string]any{"stale": true}
					err error
				)

				if err = NewDecoder(rc.make(anyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if !reflect.DeepEqual(dst, map[string]any{"n": uint64(5), "s": "ok"}) {
					t.Fatalf("Decode = %#v", dst)
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 {
					t.Fatalf("Decode empty = %#v", dst)
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})

			t.Run("map[any]any", func(t *testing.T) {
				var (
					dst = map[any]any{"stale": "old"}
					err error
				)

				if err = NewDecoder(rc.make(anyAnyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode = %v", err)
				}

				if !reflect.DeepEqual(dst, map[any]any{"k": uint64(9), uint64(1): "v"}) {
					t.Fatalf("Decode = %#v", dst)
				}

				if err = NewDecoder(rc.make(emptyWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode empty = %v", err)
				}

				if dst == nil || len(dst) != 0 {
					t.Fatalf("Decode empty = %#v", dst)
				}

				if err = NewDecoder(rc.make(nilWire)).Decode(&dst); err != nil {
					t.Fatalf("Decode nil = %v", err)
				}

				if dst != nil {
					t.Fatalf("Decode nil = %#v, want nil", dst)
				}
			})
		})
	}
}

func TestDecoderConcreteMapMidErrors(t *testing.T) {
	var tests = []struct {
		name    string
		wire    []byte
		limits  ReaderLimits
		wantErr error
		decode  func(d *Decoder) error
	}{
		{
			name:    "map[string]int64 type mismatch",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b', 0xa1, 'x'},
			wantErr: ErrTypeMismatch,
			decode: func(d *Decoder) (callErr error) {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]string type mismatch",
			wire:    []byte{0x82, 0xa1, 'a', 0xa1, '1', 0xa1, 'b', 0x02},
			wantErr: ErrTypeMismatch,
			decode: func(d *Decoder) (callErr error) {
				var dst map[string]string
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]int64 limit exceeded",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa6, 'a', 'b', 'c', 'd', 'e', 'f', 0x02},
			limits:  ReaderLimits{MaxPayloadBytes: 4},
			wantErr: ErrLimitExceeded,
			decode: func(d *Decoder) (callErr error) {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]string limit exceeded",
			wire:    []byte{0x82, 0xa1, 'a', 0xa1, '1', 0xa1, 'b', 0xa6, 'v', 'v', 'v', 'v', 'v', 'v'},
			limits:  ReaderLimits{MaxPayloadBytes: 4},
			wantErr: ErrLimitExceeded,
			decode: func(d *Decoder) (callErr error) {
				var dst map[string]string
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]int64 truncated",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) (callErr error) {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]string truncated",
			wire:    []byte{0x82, 0xa1, 'a', 0xa1, '1'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) (callErr error) {
				var dst map[string]string
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[string]any truncated",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) (callErr error) {
				var dst map[string]any
				return d.Decode(&dst)
			},
		},
		{
			name:    "map[any]any truncated",
			wire:    []byte{0x82, 0xa1, 'a', 0x01, 0xa1, 'b'},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) (callErr error) {
				var dst map[any]any
				return d.Decode(&dst)
			},
		},
	}

	var readers = decoderReuseReaders()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, rc := range readers {
				t.Run(rc.name, func(t *testing.T) {
					var (
						dec = NewDecoder(rc.make(tt.wire))
						err error
					)

					if tt.limits.MaxPayloadBytes != 0 {
						if err = dec.reflected.reader.SetLimits(tt.limits); err != nil {
							t.Fatal(err)
						}
					}

					if err = tt.decode(dec); !errors.Is(err, tt.wantErr) {
						t.Fatalf("Decode = %v, want %v", err, tt.wantErr)
					}
				})
			}
		})
	}
}

func TestDecoderTruncatedLargeHeaders(t *testing.T) {
	var tests = []struct {
		name    string
		wire    []byte
		wantErr error
		decode  func(d *Decoder) error
	}{
		{
			name:    "array32 100000 truncated",
			wire:    []byte{0xdd, 0x00, 0x01, 0x86, 0xa0, 0x01, 0x02, 0x03, 0x04},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) (callErr error) {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "array32 max uint32",
			wire:    []byte{0xdd, 0xff, 0xff, 0xff, 0xff},
			wantErr: ErrLimitExceeded,
			decode: func(d *Decoder) (callErr error) {
				var dst []int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map32 100000 truncated",
			wire:    []byte{0xdf, 0x00, 0x01, 0x86, 0xa0, 0xa1, 'a', 0x01, 0xa1},
			wantErr: io.ErrUnexpectedEOF,
			decode: func(d *Decoder) (callErr error) {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
		{
			name:    "map32 max uint32",
			wire:    []byte{0xdf, 0xff, 0xff, 0xff, 0xff},
			wantErr: ErrLimitExceeded,
			decode: func(d *Decoder) (callErr error) {
				var dst map[string]int64
				return d.Decode(&dst)
			},
		},
	}

	var readers = decoderReuseReaders()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, rc := range readers {
				t.Run(rc.name, func(t *testing.T) {
					var err = tt.decode(NewDecoder(rc.make(tt.wire)))
					if !errors.Is(err, tt.wantErr) {
						t.Fatalf("Decode = %v, want %v", err, tt.wantErr)
					}
				})
			}
		})
	}
}

func TestDecoderEncodeeDecodeeZeroAlloc(t *testing.T) {
	var (
		want = decoderReuseHook{
			ID:     -42,
			Count:  9001,
			Score:  math.Pi,
			Active: true,
		}
		output bytes.Buffer
		enc    Encoder
		dec    Decoder
		input  bytes.Reader
		got    decoderReuseHook
	)

	enc.reflected.writer.resetWithState(&enc.writerState, &output)
	var encodeAllocs = testing.AllocsPerRun(100, func() {
		output.Reset()
		enc.reflected.writer.resetWithState(&enc.writerState, &output)
		if err := enc.Encode(&want); err != nil {
			t.Fatal(err)
		}
	})

	if encodeAllocs != 0 {
		t.Fatalf("Encode allocs = %v, want 0", encodeAllocs)
	}

	var wire = output.Bytes()
	input.Reset(wire)
	dec.reflected.reader.resetWithState(&dec.readerState, &input)
	var decodeAllocs = testing.AllocsPerRun(100, func() {
		input.Reset(wire)
		dec.reflected.reader.resetWithState(&dec.readerState, &input)
		if err := dec.Decode(&got); err != nil {
			t.Fatal(err)
		}
	})

	if decodeAllocs != 0 {
		t.Fatalf("Decode allocs = %v, want 0", decodeAllocs)
	}

	if got != want {
		t.Fatalf("roundtrip = %+v, want %+v", got, want)
	}
}

func TestDecoderScalarMapBatchBoundaries(t *testing.T) {
	t.Run("int", func(t *testing.T) { testDecoderScalarMapBatches(t, -33000) })
	t.Run("int64", func(t *testing.T) { testDecoderScalarMapBatches(t, int64(-1<<40)) })
	t.Run("uint64", func(t *testing.T) { testDecoderScalarMapBatches(t, uint64(1<<40)) })
	t.Run("float64", func(t *testing.T) { testDecoderScalarMapBatches(t, 1.25) })
	t.Run("bool", func(t *testing.T) { testDecoderScalarMapBatches(t, false) })
	t.Run("string", func(t *testing.T) { testDecoderScalarMapBatches(t, "value") })
}

func testDecoderScalarMapBatches[T any](t *testing.T, value T) {
	t.Helper()
	var (
		shortKeys = make([]string, stringMapSlabBatch+1)
		longKeys  = []string{
			strings.Repeat("a", stringSlabMaxItem),
			strings.Repeat("b", stringSlabMaxItem-1),
			"cc",
			strings.Repeat("d", stringSlabMaxItem+1),
			"tail",
		}
	)

	for index := range shortKeys {
		shortKeys[index] = fmt.Sprintf("key-%02d", index)
	}

	t.Run("entry capacity", func(t *testing.T) {
		requireDecoderScalarMapBatch(t, shortKeys, value)
	})
	t.Run("byte capacity", func(t *testing.T) {
		requireDecoderScalarMapBatch(t, longKeys, value)
	})
}

func requireDecoderScalarMapBatch[T any](t *testing.T, keys []string, value T) {
	t.Helper()
	var (
		body bytes.Buffer
		w    = NewWriter(&body)
		e    = NewEncoder(&body)
		want = make(map[string]T, len(keys))
		err  error
	)

	if err = w.EncodeMapHeader(uint32(len(keys))); err != nil {
		t.Fatal(err)
	}

	for _, key := range keys {
		if err = w.EncodeString(key); err != nil {
			t.Fatal(err)
		}

		if err = e.Encode(value); err != nil {
			t.Fatal(err)
		}

		want[key] = value
	}

	if err = w.EncodeBool(true); err != nil {
		t.Fatal(err)
	}

	checkDecoderValueAndTail(t, body.Bytes(), want)
}

func TestDecoderAnyStringByteCapacity(t *testing.T) {
	var (
		items = make([]any, stringSlabSize/240+2)
		wire  bytes.Buffer
		err   error
	)

	for index := range items {
		items[index] = strings.Repeat(string(rune('a'+index)), 240)
	}

	var encoder = NewEncoder(&wire)
	if err = encoder.Encode(items); err != nil {
		t.Fatal(err)
	}

	if err = encoder.Encode(true); err != nil {
		t.Fatal(err)
	}

	checkDecoderValueAndTail(t, wire.Bytes(), items)
}

func TestDecoderDynamicMapStringBatchCarry(t *testing.T) {
	// The sixth key fits with the pending strings, but its fixstr value forces a flush.
	var (
		longValue = strings.Repeat("v", 196)
		wire      bytes.Buffer
		want      = make(map[string]any)
		err       error
	)

	var writer = NewWriter(&wire)
	const pairs = 7
	if err = writer.EncodeMapHeader(pairs); err != nil {
		t.Fatal(err)
	}

	for index := range pairs {
		var key = fmt.Sprintf("key-%02d", index)
		if err = writer.EncodeString(key); err != nil {
			t.Fatal(err)
		}

		var value = longValue
		if index == 5 {
			value = "short-str"
		}

		if err = writer.EncodeString(value); err != nil {
			t.Fatal(err)
		}

		want[key] = value
	}

	if err = writer.EncodeBool(true); err != nil {
		t.Fatal(err)
	}

	checkDecoderValueAndTail(t, wire.Bytes(), want)
}

func TestDecoderDynamicMapLongSingleKey(t *testing.T) {
	var (
		key    = strings.Repeat("k", 300)
		wire   bytes.Buffer
		writer = NewWriter(&wire)
		err    error
	)

	if err = writer.EncodeMapHeader(1); err != nil {
		t.Fatal(err)
	}

	if err = writer.EncodeString(key); err != nil {
		t.Fatal(err)
	}

	// Str8 permits an empty string even though Encoder uses fixstr for it.
	_, _ = wire.Write([]byte{0xd9, 0, 0xc3})
	checkDecoderValueAndTail(t, wire.Bytes(), map[string]any{key: ""})
}

// Each wire ends with true so an over-read is observable on every source.
func checkDecoderValueAndTail[T any](t *testing.T, wire []byte, want T) {
	t.Helper()
	for _, source := range decoderReuseReaders() {
		t.Run(source.name, func(t *testing.T) {
			var (
				d    = NewDecoder(source.make(wire))
				got  T
				next bool
				err  error
			)

			if err = d.Decode(&got); err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(got, want) {
				t.Fatalf("decoded %#v, want %#v", got, want)
			}

			if err = d.Decode(&next); err != nil || !next {
				t.Fatalf("trailing bool = %t, %v, want true", next, err)
			}
		})
	}
}

func TestDecoderScalarMapTruncation(t *testing.T) {
	t.Run("int", func(t *testing.T) { testDecoderScalarMapTruncation[int](t, []byte{0xd2, 0xff}) })
	t.Run("int64", func(t *testing.T) { testDecoderScalarMapTruncation[int64](t, []byte{0xd3, 0xff}) })
	t.Run("uint64", func(t *testing.T) { testDecoderScalarMapTruncation[uint64](t, []byte{0xcf, 1}) })
	t.Run("float64", func(t *testing.T) { testDecoderScalarMapTruncation[float64](t, []byte{0xcb, 0x3f}) })
	t.Run("bool", func(t *testing.T) { testDecoderScalarMapTruncation[bool](t, []byte{0xc3}) })
	t.Run("string", func(t *testing.T) { testDecoderScalarMapTruncation[string](t, []byte{0xd9, 0x06, 'x'}) })
}

func testDecoderScalarMapTruncation[T any](t *testing.T, partialValue []byte) {
	t.Helper()
	// The first fragment ends in an outlier key. The second supplies that
	// key but omits its value. The third cuts a typed value short.
	var (
		outlier    = strings.Repeat("x", stringSlabMaxItem+1)
		encodedKey = []byte{0x82, 0xda, byte(len(outlier) >> 8), byte(len(outlier))}
		cases      = []struct {
			name string
			wire []byte
		}{
			{name: "outlier key body", wire: append(bytes.Clone(encodedKey), 'x')},
			{name: "outlier key without value", wire: append(bytes.Clone(encodedKey), outlier...)},
			{name: "first value", wire: append([]byte{0x82, 0xa1, 'a'}, partialValue...)},
		}
	)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			requireDecoderMapTruncation[T](t, tc.wire)
		})
	}
}

func requireDecoderMapTruncation[T any](t *testing.T, wire []byte) {
	t.Helper()
	for _, source := range decoderReuseReaders() {
		t.Run(source.name, func(t *testing.T) {
			var (
				d      = NewDecoder(source.make(wire))
				target map[string]T
				err    error
			)

			if err = d.Decode(&target); !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("Decode = %v, want unexpected EOF", err)
			}

			if retryErr := d.Decode(&target); retryErr != err {
				t.Fatalf("Decode after failure = %v, want %v", retryErr, err)
			}
		})
	}
}

func TestDecoderArrayTailTags(t *testing.T) {
	var tests = []struct {
		name string
		wire []byte
		want any
	}{
		{name: "signed int tail", wire: []byte{0x92, 0x01, 0xd1, 0xfe, 0xff}, want: []int{1, -257}},
		{name: "unsigned slice signed tag", wire: []byte{0x92, 0x01, 0xd1, 0x01, 0x02}, want: []uint64{1, 258}},
		{name: "unsigned slice signed 64-bit tag", wire: []byte{0x92, 0x01, 0xd3, 0, 0, 0, 0, 0, 0, 0x01, 0x02}, want: []uint64{1, 258}},
		{name: "float32 tail", wire: []byte{0x92, 0xcb, 0x3f, 0xf0, 0, 0, 0, 0, 0, 0, 0xca, 0x40, 0, 0, 0}, want: []float64{1, 2}},
		{name: "empty str8 tail", wire: []byte{0x92, 0xa1, 'x', 0xd9, 0}, want: []string{"x", ""}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, source := range decoderReuseReaders() {
				t.Run(source.name, func(t *testing.T) {
					var target = reflect.New(reflect.TypeOf(tc.want))
					if err := NewDecoder(source.make(tc.wire)).Decode(target.Interface()); err != nil {
						t.Fatal(err)
					}

					if got := target.Elem().Interface(); !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("decoded %v, want %v", got, tc.want)
					}
				})
			}
		})
	}
}

func TestDecoderMapVisitBudgetBetweenEntries(t *testing.T) {
	// The first entry uses one visit for the key and three for its array
	// value and contained nil. The second key should remain unread.
	var (
		wire   = []byte{0x82, 0xa1, 'a', 0x91, 0xc0, 0xa1, 'b', 0xc0}
		buffer = bytes.NewBuffer(bytes.Clone(wire))
		reader = bytes.NewReader(wire)
		stream = &decoderTestReader{data: wire, maxRead: 1}
	)

	var tests = []struct {
		name      string
		source    io.Reader
		remaining func() int
	}{
		{name: "buffer", source: buffer, remaining: buffer.Len},
		{name: "bytes reader", source: reader, remaining: reader.Len},
		{name: "stream", source: stream, remaining: func() (n int) { return len(wire) - stream.position }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var (
				d      = NewDecoder(tc.source)
				target map[string]any
				err    error
			)

			d.reflected.remainingVisits = 4
			if err = d.reflected.decodeMapStringAny(&target, 0); !errors.Is(err, ErrLimitExceeded) {
				t.Fatalf("decodeMapStringAny = %v, want ErrLimitExceeded", err)
			}

			if remaining := tc.remaining(); remaining != 3 {
				t.Fatalf("remaining bytes = %d, want 3", remaining)
			}
		})
	}
}

func TestDecoderBatchStringValueLimit(t *testing.T) {
	var tests = []struct {
		name  string
		value []byte
	}{
		{name: "fixstr", value: []byte{0xa2, 'a', 'b'}},
		{name: "str8", value: []byte{0xd9, 2, 'a', 'b'}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var (
				wire   = append([]byte{0x82, 0xa1, 'k'}, tc.value...)
				source = &decoderTestReader{data: wire, maxRead: 1}
				d      = NewDecoder(source)
				target map[string]any
				err    error
			)

			if err = d.reflected.reader.SetLimits(ReaderLimits{MaxPayloadBytes: 1}); err != nil {
				t.Fatal(err)
			}

			if err = d.Decode(&target); !errors.Is(err, ErrLimitExceeded) {
				t.Fatalf("Decode = %v, want ErrLimitExceeded", err)
			}

			if source.position != len(wire)-2 {
				t.Fatalf("consumed %d bytes, want %d", source.position, len(wire)-2)
			}
		})
	}
}

func TestDecoderStructVisitBudget(t *testing.T) {
	var tests = []struct {
		name   string
		key    string
		budget uint64
	}{
		{name: "before next key", key: "Scalar", budget: 4},
		{name: "before unknown field", key: "Unknown", budget: 5},
		{name: "before scalar field", key: "Scalar", budget: 5},
		{name: "before nested struct", key: "Child", budget: 5},
		{name: "before binary field", key: "Payload", budget: 5},
		{name: "before array field", key: "Array", budget: 5},
		{name: "before string slice", key: "Names", budget: 5},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var wire = append([]byte{0x82, 0xa1, 'A', 0x91, 0xc0, 0xa0 | byte(len(tc.key))}, tc.key...)
			wire = append(wire, 0xc0)
			requireDecoderStructVisitLimit(t, wire, tc.budget, 0)
		})
	}
}

func TestDecoderStructStringSliceBudget(t *testing.T) {
	var wire = []byte{0x81, 0xa5, 'N', 'a', 'm', 'e', 's', 0x92, 0xa0, 0xa0}

	t.Run("visit limit", func(t *testing.T) {
		requireDecoderStructVisitLimit(t, wire, 3, 0)
	})
	t.Run("depth limit", func(t *testing.T) {
		requireDecoderStructVisitLimit(t, wire, 10, maximumReflectionDepth-2)
	})
}

func requireDecoderStructVisitLimit(t *testing.T, wire []byte, budget uint64, depth int) {
	t.Helper()
	type record struct {
		A       any
		Scalar  uint64
		Child   struct{ Item uint64 }
		Payload []byte
		Array   [1]uint64
		Names   []string
	}

	for _, source := range []struct {
		name string
		r    io.Reader
		peek bool
	}{
		{name: "buffer", r: bytes.NewBuffer(bytes.Clone(wire))},
		{name: "bytes reader", r: bytes.NewReader(wire)},
		{name: "stream", r: &decoderTestReader{data: wire, maxRead: 1}},
		{name: "peeked header", r: bytes.NewReader(wire), peek: true},
	} {
		t.Run(source.name, func(t *testing.T) {
			var (
				d      = NewDecoder(source.r)
				target record
				plan   = loadReflectionPlan(reflect.TypeFor[record]())
				err    error
			)

			if source.peek {
				if _, err = d.reflected.reader.peekTag(); err != nil {
					t.Fatal(err)
				}
			}

			d.reflected.remainingVisits = budget
			if err = d.reflected.decodeStruct(reflect.ValueOf(&target).Elem(), plan.fields, plan.fieldsByName, depth); !errors.Is(err, ErrLimitExceeded) {
				t.Fatalf("decodeStruct = %v, want ErrLimitExceeded", err)
			}

			if retryErr := d.Decode(&target); retryErr != err {
				t.Fatalf("Decode after failure = %v, want %v", retryErr, err)
			}
		})
	}
}

func TestDecoderBinaryReadBoundaries(t *testing.T) {
	var (
		readFailure = errors.New("source unavailable")
		retained    = []byte{9, 9, 9}
		tests       = []struct {
			name    string
			source  decoderTestReader
			want    []byte
			wantErr error
		}{
			{
				name:   "empty bin8 reuses storage",
				source: decoderTestReader{data: []byte{0xc4, 0}},
				want:   []byte{},
			},
			{
				name:   "empty reads before tag and length",
				source: decoderTestReader{data: []byte{0xc4, 2, 4, 5}, initialEmpty: 1, emptyBetween: 1},
				want:   []byte{4, 5},
			},
			{
				name:   "one read for bin8 body",
				source: decoderTestReader{data: []byte{0xc4, 3, 4, 5, 6}},
				want:   []byte{4, 5, 6},
			},
			{
				name:    "truncated bin8 length after an empty read",
				source:  decoderTestReader{data: []byte{0xc4}, emptyBetween: 1},
				wantErr: io.ErrUnexpectedEOF,
			},
			{
				name:    "truncated bin32 length",
				source:  decoderTestReader{data: []byte{0xc6, 1}, maxRead: 1},
				wantErr: io.ErrUnexpectedEOF,
			},
			{
				name:    "source failure before tag",
				source:  decoderTestReader{endErr: readFailure},
				wantErr: readFailure,
			},
		}
	)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var (
				d      = NewDecoder(&tc.source)
				target = bytes.Clone(retained)
				first  = &target[0]
				err    error
			)

			if err = d.Decode(&target); !errors.Is(err, tc.wantErr) {
				t.Fatalf("Decode = %v, want %v", err, tc.wantErr)
			}

			if tc.wantErr == nil {
				if target == nil || !bytes.Equal(target, tc.want) || &target[:cap(target)][0] != first {
					t.Fatalf("decoded %x, want %x in retained storage", target, tc.want)
				}
			}
		})
	}
}

func TestDecoderLargeBinaryPayloadBoundaries(t *testing.T) {
	var (
		payload = bytes.Repeat([]byte{0xa5}, payloadBufferSize+1)
		wire    bytes.Buffer
		err     error
	)

	if err = NewWriter(&wire).EncodeBytes(payload); err != nil {
		t.Fatal(err)
	}

	t.Run("retained capacity", func(t *testing.T) {
		var (
			target    = make([]byte, 1, len(payload))
			first     = &target[0]
			source    = &decoderTestReader{data: wire.Bytes(), maxRead: 73}
			decodeErr error
		)

		if decodeErr = NewDecoder(source).Decode(&target); decodeErr != nil {
			t.Fatal(decodeErr)
		}

		if !bytes.Equal(target, payload) || &target[0] != first {
			t.Fatalf("decoded %d bytes, want %d matching bytes in retained storage", len(target), len(payload))
		}
	})
	t.Run("stream ended during growth", func(t *testing.T) {
		var (
			source = &decoderTestReader{data: wire.Bytes()[:wire.Len()-1], maxRead: 73}
			d      = NewDecoder(source)
			target []byte
		)

		if decodeErr := d.Decode(&target); !errors.Is(decodeErr, io.ErrUnexpectedEOF) || target != nil {
			t.Fatalf("Decode = %v with %d returned bytes, want unexpected EOF and no returned slice", decodeErr, len(target))
		}
	})
}

func TestDecoderNamedCollectionFieldFailures(t *testing.T) {
	type (
		key        int16
		element    string
		collection map[key]element
	)

	var tests = []struct {
		name   string
		wire   []byte
		target any
		want   error
	}{
		{name: "map key", wire: []byte{0x81, 0xc1, 0xa0}, want: ErrInvalidFormat, target: new(collection)},
		{name: "map value", wire: []byte{0x81, 0x01, 0xc1}, want: ErrInvalidFormat, target: new(collection)},
		{name: "fixed array item", wire: []byte{0x91, 0xc1}, want: ErrInvalidFormat, target: new([1]struct{ X int })},
		{name: "nonempty interface", wire: []byte{0x01}, want: ErrUnsupportedType, target: new(io.Reader)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var d = NewDecoder(bytes.NewReader(tc.wire))
			if err := d.Decode(tc.target); !errors.Is(err, tc.want) {
				t.Fatalf("Decode = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestDecoderStructNoncanonicalFieldTags(t *testing.T) {
	type target struct {
		U     uint
		S     string
		Names []string
	}
	var tests = []struct {
		name    string
		wire    []byte
		want    target
		wantErr error
	}{
		{name: "empty str8", wire: []byte{0x81, 0xa1, 'S', 0xd9, 0}},
		{name: "empty array16", wire: []byte{0x81, 0xa5, 'N', 'a', 'm', 'e', 's', 0xdc, 0, 0}, want: target{Names: []string{}}},
		{name: "single str8 in array", wire: []byte{0x81, 0xa5, 'N', 'a', 'm', 'e', 's', 0x91, 0xd9, 1, 'x'}, want: target{Names: []string{"x"}}},
		{name: "negative fixint for uint", wire: []byte{0x81, 0xa1, 'U', 0xff}, wantErr: ErrOverflow},
		{name: "truncated map32 header", wire: []byte{0xdf, 0, 0, 0}, wantErr: io.ErrUnexpectedEOF},
		{name: "string32 key with missing value", wire: []byte{0x81, 0xdb, 0, 0, 0, 1, 'S'}, wantErr: io.ErrUnexpectedEOF},
		{name: "string32 key without array header", wire: []byte{0x81, 0xdb, 0, 0, 0, 5, 'N', 'a', 'm', 'e', 's'}, wantErr: io.ErrUnexpectedEOF},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, source := range decoderReuseReaders() {
				t.Run(source.name, func(t *testing.T) {
					var got target
					if err := NewDecoder(source.make(tc.wire)).Decode(&got); !errors.Is(err, tc.wantErr) {
						t.Fatalf("Decode = %v, want %v", err, tc.wantErr)
					}

					if tc.wantErr == nil && !reflect.DeepEqual(got, tc.want) {
						t.Fatalf("decoded %#v, want %#v", got, tc.want)
					}
				})
			}
		})
	}
}

func TestDecoderUnsignedArrayRejectsSignedNegatives(t *testing.T) {
	var tests = []struct {
		name string
		body []byte
	}{
		{name: "negative fixint", body: []byte{0xff}},
		{name: "int8", body: []byte{0xd0, 0xff}},
		{name: "int16", body: []byte{0xd1, 0xff, 0xff}},
		{name: "int32", body: []byte{0xd2, 0xff, 0xff, 0xff, 0xff}},
		{name: "int64", body: []byte{0xd3, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var (
				tail = bytes.Repeat([]byte{0xc0}, 9)
				wire = append([]byte{0x92, 1}, tc.body...)
			)

			wire = append(wire, tail...)

			for _, source := range decoderReuseReaders() {
				t.Run(source.name, func(t *testing.T) {
					var (
						input  = source.make(wire)
						target []uint64
						rest   []byte
						err    error
					)

					if err = NewDecoder(input).Decode(&target); !errors.Is(err, ErrOverflow) {
						t.Fatalf("Decode = %v, want ErrOverflow", err)
					}

					if rest, err = io.ReadAll(input); err != nil {
						t.Fatal(err)
					}

					if !bytes.Equal(rest, tail) {
						t.Fatalf("remaining bytes = %x, want %x", rest, tail)
					}
				})
			}
		})
	}
}

func TestDecoderMissingCollectionBodies(t *testing.T) {
	var (
		longHeader = binary.BigEndian.AppendUint16([]byte{0xda}, stringSlabMaxItem+1)
		longKey    = append(bytes.Clone(longHeader), bytes.Repeat([]byte{'k'}, stringSlabMaxItem+1)...)
		tests      = []struct {
			name   string
			wire   []byte
			target any
		}{
			{name: "string slice", wire: append([]byte{0x92, 0xa0}, longHeader...), target: new([]string)},
			{name: "string map", wire: append([]byte{0x82, 0xa1, 'k'}, longHeader...), target: new(map[string]string)},
			{name: "dynamic map missing value", wire: append([]byte{0x82}, longKey...), target: new(map[string]any)},
			{name: "final float32", wire: []byte{0x82, 0xa1, 'a', 0xca, 0, 0, 0, 0, 0xa1, 'b', 0xca, 0}, target: new(map[string]float64)},
			{name: "large string array", wire: []byte{0xdc, 0, maxInitialSliceCap + 1, 0xa0}, target: new([]string)},
		}
	)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, src := range decoderReuseReaders() {
				t.Run(src.name, func(t *testing.T) {
					var (
						d      = NewDecoder(src.make(tc.wire))
						target = reflect.New(reflect.TypeOf(tc.target).Elem()).Interface()
						err    error
					)

					if err = d.Decode(target); !errors.Is(err, io.ErrUnexpectedEOF) {
						t.Fatalf("Decode = %v, want unexpected EOF", err)
					}

					if retry := d.Decode(target); retry != err {
						t.Fatalf("second Decode = %v, want stored error %v", retry, err)
					}
				})
			}
		})
	}
}

func TestDecoderGrowingInt64Slice(t *testing.T) {
	var (
		want = make([]int64, maxInitialSliceCap+1)
		wire []byte
	)

	for i := range want {
		want[i] = int64(i) - 32
	}
	wire = append(encodeDecoderFixture(t, want), 0xc3)
	checkDecoderValueAndTail(t, wire, want)
}

func TestDecoderFragmentedBinaryLength(t *testing.T) {
	var (
		src = &decoderTestReader{data: []byte{0xc4, 1, 42}, emptyBetween: 1}
		got []byte
	)

	if err := NewDecoder(src).Decode(&got); err != nil || !bytes.Equal(got, []byte{42}) {
		t.Fatalf("binary = %x, %v", got, err)
	}
}

func TestDecoderEmptyStringArrayField(t *testing.T) {
	type record struct{ S []string }
	checkDecoderValueAndTail(t, []byte{0x81, 0xa1, 'S', 0x90, 0xc3}, record{S: []string{}})
}

func TestDecoderIgnoredFieldReadError(t *testing.T) {
	type record struct{ H decoderTestDecodee }
	for _, src := range decoderReuseReaders() {
		t.Run(src.name, func(t *testing.T) {
			var (
				input  = src.make([]byte{0x81, 0xa1, 'H', 0xc1, 0xc3})
				d      = NewDecoder(input)
				target record
				err    error
			)

			target.H.decode = func(r Reader) (hookErr error) {
				_, _ = r.DecodeBool()
				return nil
			}
			if err = d.Decode(&target); !errors.Is(err, ErrInvalidFormat) || target.H.calls != 1 {
				t.Fatalf("Decode = %v, hook calls = %d", err, target.H.calls)
			}

			if retry := d.Decode(&target); retry != err || target.H.calls != 1 {
				t.Fatalf("retry = %v, hook calls = %d", retry, target.H.calls)
			}
		})
	}
}

func TestDecoderStringMapOutlierAfterPendingPair(t *testing.T) {
	// Fix the order on the wire so the large value flushes a pending pair.
	var (
		large = strings.Repeat("z", stringSlabMaxItem+1)
		wire  = []byte{0x82, 0xa1, 'a', 0xa1, 'v', 0xa1, 'b', 0xda}
		want  = map[string]string{"a": "v", "b": large}
	)

	wire = binary.BigEndian.AppendUint16(wire, uint16(len(large)))
	wire = append(wire, large...)
	wire = append(wire, 0xc3)
	checkDecoderValueAndTail(t, wire, want)
}
