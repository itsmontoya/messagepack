package messagepack

import (
	"bytes"
	"errors"
	"io"
	"math"
	"reflect"
	"testing"
)

type differentialDomainStruct struct {
	ID      int64
	Name    string
	Payload []byte
	Score   float32
	Active  bool
}

func fuzzSentinelClass(err error) (class string) {
	if err == nil {
		return "nil"
	}

	switch {
	case errors.Is(err, io.ErrUnexpectedEOF):
		return "ErrUnexpectedEOF"
	case errors.Is(err, io.EOF):
		return "EOF"
	case errors.Is(err, ErrInvalidFormat):
		return "ErrInvalidFormat"
	case errors.Is(err, ErrUnsupportedType):
		return "ErrUnsupportedType"
	case errors.Is(err, ErrTypeMismatch):
		return "ErrTypeMismatch"
	case errors.Is(err, ErrOverflow):
		return "ErrOverflow"
	case errors.Is(err, ErrLimitExceeded):
		return "ErrLimitExceeded"
	case errors.Is(err, ErrInvalidArgument):
		return "ErrInvalidArgument"
	default:
		return err.Error()
	}
}

func fuzzIsNaNKey(key reflect.Value) (nan bool) {
	if key.Kind() == reflect.Interface {
		if key.IsNil() {
			return false
		}

		key = key.Elem()
	}

	switch key.Kind() {
	case reflect.Float32:
		return math.IsNaN(float64(float32(key.Float())))
	case reflect.Float64:
		return math.IsNaN(key.Float())
	default:
		return false
	}
}

func fuzzNaNKeyEqual(a reflect.Value, b reflect.Value) (equal bool) {
	if a.Kind() == reflect.Interface {
		a = a.Elem()
	}

	if b.Kind() == reflect.Interface {
		b = b.Elem()
	}

	if a.Type() != b.Type() {
		return false
	}

	switch a.Kind() {
	case reflect.Float32:
		return math.Float32bits(float32(a.Float())) == math.Float32bits(float32(b.Float()))
	case reflect.Float64:
		return math.Float64bits(a.Float()) == math.Float64bits(b.Float())
	default:
		return false
	}
}

func fuzzMapsBitEqual(va reflect.Value, vb reflect.Value) (equal bool) {
	if va.IsNil() != vb.IsNil() || va.Len() != vb.Len() {
		return false
	}

	type mapEntry struct {
		key   reflect.Value
		value any
	}

	var (
		nanA []mapEntry
		nanB []mapEntry
		iter = va.MapRange()
	)

	for iter.Next() {
		var key = iter.Key()
		if fuzzIsNaNKey(key) {
			nanA = append(nanA, mapEntry{key: key, value: iter.Value().Interface()})
			continue
		}

		var bv = vb.MapIndex(key)
		if !bv.IsValid() || !fuzzValuesBitEqual(iter.Value().Interface(), bv.Interface()) {
			return false
		}
	}

	if len(nanA) == 0 {
		return true
	}

	iter = vb.MapRange()
	for iter.Next() {
		var key = iter.Key()
		if fuzzIsNaNKey(key) {
			nanB = append(nanB, mapEntry{key: key, value: iter.Value().Interface()})
		}
	}

	if len(nanA) != len(nanB) {
		return false
	}

	var matched = make([]bool, len(nanB))
	for _, entryA := range nanA {
		var found bool
		for index, entryB := range nanB {
			if matched[index] {
				continue
			}

			if fuzzNaNKeyEqual(entryA.key, entryB.key) && fuzzValuesBitEqual(entryA.value, entryB.value) {
				matched[index] = true
				found = true
				break
			}
		}

		if !found {
			return false
		}
	}

	return true
}

func fuzzValuesBitEqual(a any, b any) (equal bool) {
	if a == nil || b == nil {
		return a == b
	}

	var (
		va = reflect.ValueOf(a)
		vb = reflect.ValueOf(b)
	)

	if va.Type() != vb.Type() {
		return false
	}

	switch va.Kind() {
	case reflect.Float32:
		return math.Float32bits(float32(va.Float())) == math.Float32bits(float32(vb.Float()))
	case reflect.Float64:
		return math.Float64bits(va.Float()) == math.Float64bits(vb.Float())
	case reflect.Slice:
		if va.IsNil() != vb.IsNil() || va.Len() != vb.Len() {
			return false
		}

		for index := 0; index < va.Len(); index++ {
			if !fuzzValuesBitEqual(va.Index(index).Interface(), vb.Index(index).Interface()) {
				return false
			}
		}

		return true
	case reflect.Map:
		return fuzzMapsBitEqual(va, vb)
	case reflect.Struct:
		for index := 0; index < va.NumField(); index++ {
			if !fuzzValuesBitEqual(va.Field(index).Interface(), vb.Field(index).Interface()) {
				return false
			}
		}

		return true
	case reflect.Interface:
		if va.IsNil() != vb.IsNil() {
			return false
		}

		if va.IsNil() {
			return true
		}

		return fuzzValuesBitEqual(va.Elem().Interface(), vb.Elem().Interface())
	default:
		return reflect.DeepEqual(a, b)
	}
}

func FuzzHotPathDifferentialDecode(f *testing.F) {
	var (
		structWire bytes.Buffer
		sample     = differentialDomainStruct{
			ID:      42,
			Name:    "ada",
			Payload: []byte{1, 2, 3},
			Score:   math.Float32frombits(0x7f812345),
			Active:  true,
		}
		err error
	)

	if err = NewEncoder(&structWire).Encode(&sample); err != nil {
		f.Fatal(err)
	}

	var seeds = [][]byte{
		{},
		{0xc0},
		{0xc1},
		{0xc3},
		{0x2a},
		{0xff},
		{0xd4, 0x01, 0x02},
		{0xc7, 0x02, 0x01, 0xaa, 0xbb},
		{0xc9, 0x00, 0x00, 0x00, 0x01, 0x02, 0x03},
		{0xc6, 0xff, 0xff, 0xff, 0xff},
		{0xdb, 0xff, 0xff, 0xff, 0xff},
		{0xdd, 0xff, 0xff, 0xff, 0xff},
		{0xdf, 0xff, 0xff, 0xff, 0xff},
		{0x93, 0x01, 0x02, 0x03},
		{0x82, 0xa1, 'a', 0x01, 0xa1, 'b', 0xc0},
		{0xca, 0x7f, 0x81, 0x23, 0x45},
		{0xcb, 0x7f, 0xf8, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01},
		{0x91, 0x91, 0x91, 0xc0},
		{0x81, 0x90, 0xc0},
		{0x82, 0x30, 0x30, 0xca, 0x7f, 0xc0, 0x00, 0x00, 0x30},
		structWire.Bytes(),
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, wire []byte) {
		if len(wire) > 4096 {
			t.Skip()
		}

		var targets = []struct {
			name string
			make func() any
		}{
			{name: "any", make: func() any { return new(any) }},
			{name: "[]int64", make: func() any { return new([]int64) }},
			{name: "map[string]any", make: func() any { return new(map[string]any) }},
			{name: "struct", make: func() any { return new(differentialDomainStruct) }},
		}

		for _, target := range targets {
			var (
				bufInput    = bytes.NewBuffer(append([]byte(nil), wire...))
				readerInput = bytes.NewReader(append([]byte(nil), wire...))
				streamInput = &decoderTestReader{data: append([]byte(nil), wire...), maxRead: 1}
				decBuf      = NewDecoder(bufInput)
				decReader   = NewDecoder(readerInput)
				decStream   = NewDecoder(streamInput)
				valBuf      = target.make()
				valReader   = target.make()
				valStream   = target.make()
				limits      = ReaderLimits{MaxPayloadBytes: 4096}
			)

			if err = decBuf.reflected.reader.SetLimits(limits); err != nil {
				t.Fatal(err)
			}

			if err = decReader.reflected.reader.SetLimits(limits); err != nil {
				t.Fatal(err)
			}

			if err = decStream.reflected.reader.SetLimits(limits); err != nil {
				t.Fatal(err)
			}

			var (
				errBuf    = decBuf.Decode(valBuf)
				errReader = decReader.Decode(valReader)
				errStream = decStream.Decode(valStream)
				clsBuf    = fuzzSentinelClass(errBuf)
				clsReader = fuzzSentinelClass(errReader)
				clsStream = fuzzSentinelClass(errStream)
			)

			if clsBuf != clsReader || clsBuf != clsStream {
				t.Fatalf("target %s sentinel mismatch: buffer=%v(%s) reader=%v(%s) stream=%v(%s)",
					target.name, errBuf, clsBuf, errReader, clsReader, errStream, clsStream)
			}

			if errBuf != nil {
				continue
			}

			var (
				elemBuf    = reflect.ValueOf(valBuf).Elem().Interface()
				elemReader = reflect.ValueOf(valReader).Elem().Interface()
				elemStream = reflect.ValueOf(valStream).Elem().Interface()
			)

			if !fuzzValuesBitEqual(elemBuf, elemReader) || !fuzzValuesBitEqual(elemBuf, elemStream) {
				t.Fatalf("target %s value mismatch: buffer=%#v reader=%#v stream=%#v",
					target.name, elemBuf, elemReader, elemStream)
			}
		}
	})
}
