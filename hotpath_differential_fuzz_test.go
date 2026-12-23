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
	case reflect.Ptr:
		if va.IsNil() != vb.IsNil() {
			return false
		}

		if va.IsNil() {
			return true
		}

		return fuzzValuesBitEqual(va.Elem().Interface(), vb.Elem().Interface())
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

func buildFuzzRefillMapSeed(tailKey string, tailWire []byte, trailer []byte) (out []byte) {
	out = appendSafetyMapHeader(out, 10)
	for index := 0; index < 9; index++ {
		out = appendSafetyString(out, fmt.Sprintf("pad-%02d-%s", index, strings.Repeat("x", 24)))
		out = append(out, byte(index))
	}

	out = appendSafetyString(out, tailKey)
	out = append(out, tailWire...)
	out = append(out, trailer...)
	return out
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

	var (
		trailer           = appendSafetyString(nil, "trailing")
		overflowMapSeed   = buildFuzzRefillMapSeed("overflow", []byte{0xcf, 0x80, 0, 0, 0, 0, 0, 0, 0}, trailer)
		negInt64MapSeed   = buildFuzzRefillMapSeed("neg-i64", []byte{0xd3, 0xff, 0xff, 0xff, 0xff, 0xff, 0xfe, 0x79, 0x60}, trailer)
		nanFloatMapSeed   = buildFuzzRefillMapSeed("nan-f32", []byte{0xca, 0x7f, 0x81, 0x23, 0x45}, trailer)
		highUint32MapSeed = buildFuzzRefillMapSeed("u32-hi", []byte{0xce, 0x80, 0x00, 0x00, 0x01}, trailer)
		neverUsedMapSeed  = buildFuzzRefillMapSeed("bad-tag", []byte{0xc1}, trailer)
		longStringMapSeed = buildFuzzRefillMapSeed("long-str-key-over-16", appendSafetyString(nil, strings.Repeat("s", 20)), trailer)
		seeds             = [][]byte{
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
			{0x81, 0xb4, '0', '1', '2', '3', '4', '5', '6', '7', '8', '9', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 0x01},
			overflowMapSeed,
			negInt64MapSeed,
			nanFloatMapSeed,
			highUint32MapSeed,
			neverUsedMapSeed,
			longStringMapSeed,
			structWire.Bytes(),
		}
	)

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, wire []byte) {
		if len(wire) > 4096 {
			t.Skip()
		}

		var (
			targets = []struct {
				name string
				make func() any
			}{
				{name: "any", make: func() any { return new(any) }},
				{name: "[]any", make: func() any { return new([]any) }},
				{name: "[]string", make: func() any { return new([]string) }},
				{name: "[]int64", make: func() any { return new([]int64) }},
				{name: "[]uint64", make: func() any { return new([]uint64) }},
				{name: "[]float64", make: func() any { return new([]float64) }},
				{name: "map[string]any", make: func() any { return new(map[string]any) }},
				{name: "map[string]int", make: func() any { return new(map[string]int) }},
				{name: "map[string]int64", make: func() any { return new(map[string]int64) }},
				{name: "map[string]uint64", make: func() any { return new(map[string]uint64) }},
				{name: "map[string]float64", make: func() any { return new(map[string]float64) }},
				{name: "map[string]bool", make: func() any { return new(map[string]bool) }},
				{name: "map[string]string", make: func() any { return new(map[string]string) }},
				{name: "struct", make: func() any { return new(differentialDomainStruct) }},
			}
			limitCases = []ReaderLimits{
				{MaxPayloadBytes: 4096},
				{MaxPayloadBytes: 16},
			}
		)

		for _, limits := range limitCases {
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
					remBuf    = bufInput.Len()
					remReader = readerInput.Len()
					remStream = len(streamInput.data) - streamInput.position
				)

				if clsBuf != clsReader || clsBuf != clsStream {
					t.Fatalf("target %s limit=%d sentinel mismatch: buffer=%v(%s) reader=%v(%s) stream=%v(%s)",
						target.name, limits.MaxPayloadBytes, errBuf, clsBuf, errReader, clsReader, errStream, clsStream)
				}

				if remBuf != remReader || remBuf != remStream {
					t.Fatalf("target %s limit=%d remaining mismatch: buffer=%d reader=%d stream=%d (err=%v)",
						target.name, limits.MaxPayloadBytes, remBuf, remReader, remStream, errBuf)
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
					t.Fatalf("target %s limit=%d value mismatch: buffer=%#v reader=%#v stream=%#v",
						target.name, limits.MaxPayloadBytes, elemBuf, elemReader, elemStream)
				}
			}
		}
	})
}

func assertSliceEncodeParity(t *testing.T, label string, value any, preConsume bool) {
	t.Helper()

	var (
		fastBuf   bytes.Buffer
		streamBuf bytes.Buffer
		streamDst = &hotPathStreamWriter{buffer: &streamBuf}
		fastErr   error
		streamErr error
	)

	if preConsume {
		fastBuf.WriteString("discard-me")
		_ = fastBuf.Next(len("discard-me"))
		fastBuf.WriteString("prefix:")
		streamBuf.WriteString("prefix:")
	}

	fastErr = NewEncoder(&fastBuf).Encode(value)
	streamErr = NewEncoder(streamDst).Encode(value)
	if fastErr != nil || streamErr != nil {
		t.Fatalf("%s encode error: fast=%v stream=%v", label, fastErr, streamErr)
	}

	if !bytes.Equal(fastBuf.Bytes(), streamBuf.Bytes()) {
		t.Fatalf("%s wire mismatch (preConsume=%v): fast=%d bytes stream=%d bytes",
			label, preConsume, fastBuf.Len(), streamBuf.Len())
	}
}

func FuzzHotPathDifferentialSliceEncode(f *testing.F) {
	var (
		nanBits   [16]byte
		largeData = make([]byte, 72*8)
	)

	binary.BigEndian.PutUint64(nanBits[0:8], 0x7ff0000000000001)
	binary.BigEndian.PutUint64(nanBits[8:16], 0x7ff8000000000005)
	for index := range largeData {
		largeData[index] = byte(index*37 + 13)
	}

	f.Add([]byte{}, uint8(0))
	f.Add([]byte{0x00, 0x7f, 0x80, 0xff}, uint8(1))
	f.Add(nanBits[:], uint8(1))
	f.Add([]byte{0xff, 0xfe, 0x00, 0x80, 0xc0, 0xaf}, uint8(0))
	f.Add(largeData, uint8(0))
	f.Add(largeData, uint8(1))

	f.Fuzz(func(t *testing.T, data []byte, flags uint8) {
		if len(data) > 4096 {
			t.Skip()
		}

		var (
			preConsume = flags&1 != 0
			int64s     []int64
			ints       []int
			uint64s    []uint64
			float64s   []float64
			bools      []bool
			strs       []string
			words      = len(data) / 8
		)

		if len(data) > 0 {
			if words == 0 {
				words = 1
			}

			int64s = make([]int64, words)
			ints = make([]int, words)
			uint64s = make([]uint64, words)
			float64s = make([]float64, words)
			bools = make([]bool, len(data))
			strs = make([]string, words)
			for index := 0; index < words; index++ {
				var (
					chunk [8]byte
					start = index * 8
					end   = start + 8
				)

				if end > len(data) {
					end = len(data)
				}

				copy(chunk[:], data[start:end])
				var raw = binary.BigEndian.Uint64(chunk[:])
				int64s[index] = int64(raw)
				ints[index] = int(raw)
				uint64s[index] = raw
				float64s[index] = math.Float64frombits(raw)
				strs[index] = string(data[start:end])
			}

			for index, b := range data {
				bools[index] = b&1 != 0
			}
		}

		assertSliceEncodeParity(t, "[]int64", int64s, preConsume)
		assertSliceEncodeParity(t, "*[]int64", &int64s, preConsume)
		assertSliceEncodeParity(t, "[]int", ints, preConsume)
		assertSliceEncodeParity(t, "*[]int", &ints, preConsume)
		assertSliceEncodeParity(t, "[]uint64", uint64s, preConsume)
		assertSliceEncodeParity(t, "*[]uint64", &uint64s, preConsume)
		assertSliceEncodeParity(t, "[]float64", float64s, preConsume)
		assertSliceEncodeParity(t, "*[]float64", &float64s, preConsume)
		assertSliceEncodeParity(t, "[]bool", bools, preConsume)
		assertSliceEncodeParity(t, "*[]bool", &bools, preConsume)
		assertSliceEncodeParity(t, "[]string", strs, preConsume)
		assertSliceEncodeParity(t, "*[]string", &strs, preConsume)
	})
}

type differentialNestedStruct struct {
	Code  int64
	Label string
	Ratio float64
}

type differentialRichStruct struct {
	ID      int64
	Count   uint64
	Name    string
	Payload []byte
	Tags    []string
	Score   float32
	Ratio   float64
	Active  bool
	Nested  differentialNestedStruct
	OptID   *int64
	OptName *string
	OptVal  *float64
}

func splitMapEntryKeyValue(t *testing.T, label string, entry []byte) (keyWire []byte, valWire []byte) {
	t.Helper()

	var (
		src = bytes.NewReader(entry)
		r   = NewReader(src)
		err error
	)

	if _, err = r.DecodeString(); err != nil {
		t.Fatalf("%s decode entry key failed: %v", label, err)
	}

	var split = len(entry) - src.Len()
	return entry[:split], entry[split:]
}

func isWireMapTag(wire []byte) (isMap bool) {
	if len(wire) == 0 {
		return false
	}

	var tag = wire[0]
	return (tag >= 0x80 && tag <= 0x8f) || tag == 0xde || tag == 0xdf
}

func assertMapWireEqual(t *testing.T, label string, fastWire []byte, streamWire []byte) {
	t.Helper()

	var (
		fastHeader, fastEntries     = parseSafetyMapWireEntries(t, fastWire)
		streamHeader, streamEntries = parseSafetyMapWireEntries(t, streamWire)
	)

	if !bytes.Equal(fastHeader, streamHeader) {
		t.Fatalf("%s map header mismatch: fast=%x stream=%x", label, fastHeader, streamHeader)
	}

	if len(fastEntries) != len(streamEntries) {
		t.Fatalf("%s map entry count mismatch: fast=%d stream=%d", label, len(fastEntries), len(streamEntries))
	}

	for key, fastEntry := range fastEntries {
		var streamEntry, ok = streamEntries[key]
		if !ok {
			t.Fatalf("%s missing key %q in stream map wire", label, key)
		}

		if bytes.Equal(fastEntry, streamEntry) {
			continue
		}

		var (
			fastKey, fastVal     = splitMapEntryKeyValue(t, label, fastEntry)
			streamKey, streamVal = splitMapEntryKeyValue(t, label, streamEntry)
		)

		if !bytes.Equal(fastKey, streamKey) {
			t.Fatalf("%s key wire mismatch for %q: fast=%x stream=%x", label, key, fastKey, streamKey)
		}

		if isWireMapTag(fastVal) && isWireMapTag(streamVal) {
			assertMapWireEqual(t, label+"["+key+"]", fastVal, streamVal)
			continue
		}

		t.Fatalf("%s value wire mismatch for key %q: fast=%x stream=%x", label, key, fastVal, streamVal)
	}
}

func assertMapEncodeParity(t *testing.T, label string, value any, preConsume bool) {
	t.Helper()

	var (
		fastBuf   bytes.Buffer
		streamBuf bytes.Buffer
		streamDst = &hotPathStreamWriter{buffer: &streamBuf}
		prefix    = ""
		fastErr   error
		streamErr error
	)

	if preConsume {
		prefix = "prefix:"
		fastBuf.WriteString("discard-me")
		_ = fastBuf.Next(len("discard-me"))
		fastBuf.WriteString(prefix)
		streamBuf.WriteString(prefix)
	}

	fastErr = NewEncoder(&fastBuf).Encode(value)
	streamErr = NewEncoder(streamDst).Encode(value)
	if fastErr != nil || streamErr != nil {
		t.Fatalf("%s encode error: fast=%v stream=%v", label, fastErr, streamErr)
	}

	var (
		fastRaw   = fastBuf.Bytes()
		streamRaw = streamBuf.Bytes()
		prefixLen = len(prefix)
	)

	if len(fastRaw) < prefixLen || len(streamRaw) < prefixLen ||
		!bytes.Equal(fastRaw[:prefixLen], streamRaw[:prefixLen]) {
		t.Fatalf("%s prefix mismatch (preConsume=%v)", label, preConsume)
	}

	var (
		fastWire   = fastRaw[prefixLen:]
		streamWire = streamRaw[prefixLen:]
	)

	if (len(fastWire) == 1 && fastWire[0] == 0xc0) || (len(streamWire) == 1 && streamWire[0] == 0xc0) {
		if !bytes.Equal(fastWire, streamWire) {
			t.Fatalf("%s nil map mismatch: fast=%x stream=%x", label, fastWire, streamWire)
		}

		return
	}

	assertMapWireEqual(t, label, fastWire, streamWire)
}

func FuzzHotPathDifferentialMapEncode(f *testing.F) {
	var (
		floatSeed [40]byte
		largeData = make([]byte, 40*8)
	)

	binary.BigEndian.PutUint64(floatSeed[0:8], 0x7ff0000000000001)  // signaling NaN
	binary.BigEndian.PutUint64(floatSeed[8:16], 0x7ff8000000000005) // quiet NaN
	binary.BigEndian.PutUint64(floatSeed[16:24], math.Float64bits(math.Inf(1)))
	binary.BigEndian.PutUint64(floatSeed[24:32], math.Float64bits(math.Inf(-1)))
	binary.BigEndian.PutUint64(floatSeed[32:40], math.Float64bits(math.Copysign(0, -1)))
	for index := range largeData {
		largeData[index] = byte(index*29 + 7)
	}

	f.Add([]byte{}, uint8(0))
	f.Add([]byte{0x00, 0x7f, 0x80, 0xff}, uint8(1))
	f.Add(floatSeed[:], uint8(0))
	f.Add(floatSeed[:], uint8(1))
	f.Add(largeData, uint8(0))
	f.Add(largeData, uint8(1))

	f.Fuzz(func(t *testing.T, data []byte, flags uint8) {
		if len(data) > 4096 {
			t.Skip()
		}

		var (
			preConsume = flags&1 != 0
			int64s     map[string]int64
			ints       map[string]int
			uint64s    map[string]uint64
			float64s   map[string]float64
			bools      map[string]bool
			strs       map[string]string
			anys       map[string]any
			words      = len(data) / 8
		)

		if len(data) > 0 {
			if words == 0 {
				words = 1
			}

			int64s = make(map[string]int64, words)
			ints = make(map[string]int, words)
			uint64s = make(map[string]uint64, words)
			float64s = make(map[string]float64, words+4)
			bools = make(map[string]bool, words)
			strs = make(map[string]string, words)
			anys = make(map[string]any, words+2)

			var nestedMap = make(map[string]any, 3)
			for index := 0; index < words; index++ {
				var (
					chunk [8]byte
					start = index * 8
					end   = start + 8
					key   = fmt.Sprintf("k%d", index)
				)

				if end > len(data) {
					end = len(data)
				}

				copy(chunk[:], data[start:end])
				var raw = binary.BigEndian.Uint64(chunk[:])
				int64s[key] = int64(raw)
				ints[key] = int(raw)
				uint64s[key] = raw
				float64s[key] = math.Float64frombits(raw)
				bools[key] = raw&1 != 0
				strs[key] = string(data[start:end])

				switch index % 6 {
				case 0:
					anys[key] = int64(raw)
				case 1:
					anys[key] = raw
				case 2:
					anys[key] = math.Float64frombits(raw)
				case 3:
					anys[key] = raw&1 != 0
				case 4:
					anys[key] = string(data[start:end])
				default:
					anys[key] = nil
				}

				if index < 3 {
					nestedMap[key] = int64(raw)
				}
			}

			float64s["nan"] = math.NaN()
			float64s["pos_inf"] = math.Inf(1)
			float64s["neg_inf"] = math.Inf(-1)
			float64s["neg_zero"] = math.Copysign(0, -1)
			anys["nested_slice"] = []any{int64(len(data)), "tag", true, nil, math.Copysign(0, -1)}
			anys["nested_map"] = nestedMap
		}

		assertMapEncodeParity(t, "map[string]int64", int64s, preConsume)
		assertMapEncodeParity(t, "map[string]int", ints, preConsume)
		assertMapEncodeParity(t, "map[string]uint64", uint64s, preConsume)
		assertMapEncodeParity(t, "map[string]float64", float64s, preConsume)
		assertMapEncodeParity(t, "map[string]bool", bools, preConsume)
		assertMapEncodeParity(t, "map[string]string", strs, preConsume)
		assertMapEncodeParity(t, "map[string]any", anys, preConsume)
	})
}

func FuzzHotPathDifferentialStructDecode(f *testing.F) {
	var (
		optID   int64 = -77
		optName       = "grace"
		optVal        = math.Float64frombits(0x7ff8000000000005)
		sample        = differentialRichStruct{
			ID:      42,
			Count:   1024,
			Name:    "ada",
			Payload: []byte{1, 2, 3, 4},
			Tags:    []string{"alpha", "beta"},
			Score:   math.Float32frombits(0x7f812345),
			Ratio:   math.Copysign(0, -1),
			Active:  true,
			Nested: differentialNestedStruct{
				Code:  9,
				Label: "inner",
				Ratio: math.Inf(1),
			},
			OptID:   &optID,
			OptName: &optName,
			OptVal:  &optVal,
		}
		structWire bytes.Buffer
		err        error
	)

	if err = NewEncoder(&structWire).Encode(&sample); err != nil {
		f.Fatal(err)
	}

	var (
		fullBytes = structWire.Bytes()
		mixedMap  []byte
	)

	mixedMap = appendSafetyMapHeader(mixedMap, 7)
	mixedMap = appendSafetyString(mixedMap, "UnknownField")
	mixedMap = append(mixedMap, 0x92, 0x01, 0x02)
	mixedMap = appendSafetyString(mixedMap, "ID")
	mixedMap = append(mixedMap, 0x05)
	mixedMap = appendSafetyString(mixedMap, "ID")
	mixedMap = append(mixedMap, 0x09)
	mixedMap = appendSafetyString(mixedMap, "OptName")
	mixedMap = append(mixedMap, 0xc0)
	mixedMap = appendSafetyString(mixedMap, "Tags")
	mixedMap = append(mixedMap, 0x92, 0xa1, 'x', 0xa1, 'y')
	mixedMap = appendSafetyString(mixedMap, "Nested")
	mixedMap = appendSafetyMapHeader(mixedMap, 1)
	mixedMap = appendSafetyString(mixedMap, "Label")
	mixedMap = appendSafetyString(mixedMap, "override")
	mixedMap = appendSafetyString(mixedMap, "Active")
	mixedMap = append(mixedMap, 0xc3)

	var (
		badTagMap []byte
		seeds     = [][]byte{
			{},
			{0xc0},
			{0xc1},
			fullBytes,
			fullBytes[:len(fullBytes)/2],
			fullBytes[:len(fullBytes)-1],
			mixedMap,
		}
	)

	badTagMap = appendSafetyMapHeader(badTagMap, 1)
	badTagMap = appendSafetyString(badTagMap, "ID")
	badTagMap = append(badTagMap, 0xc1)
	seeds = append(seeds, badTagMap)

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, wire []byte) {
		if len(wire) > 4096 {
			t.Skip()
		}

		var limitCases = []ReaderLimits{
			{MaxPayloadBytes: 4096},
			{MaxPayloadBytes: 16},
		}

		for _, limits := range limitCases {
			var (
				bufInput    = bytes.NewBuffer(append([]byte(nil), wire...))
				readerInput = bytes.NewReader(append([]byte(nil), wire...))
				streamInput = &decoderTestReader{data: append([]byte(nil), wire...), maxRead: 1}
				decBuf      = NewDecoder(bufInput)
				decReader   = NewDecoder(readerInput)
				decStream   = NewDecoder(streamInput)
				valBuf      differentialRichStruct
				valReader   differentialRichStruct
				valStream   differentialRichStruct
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
				errBuf    = decBuf.Decode(&valBuf)
				errReader = decReader.Decode(&valReader)
				errStream = decStream.Decode(&valStream)
				clsBuf    = fuzzSentinelClass(errBuf)
				clsReader = fuzzSentinelClass(errReader)
				clsStream = fuzzSentinelClass(errStream)
				remBuf    = bufInput.Len()
				remReader = readerInput.Len()
				remStream = len(streamInput.data) - streamInput.position
			)

			if clsBuf != clsReader || clsBuf != clsStream {
				t.Fatalf("struct limit=%d sentinel mismatch: buffer=%v(%s) reader=%v(%s) stream=%v(%s)",
					limits.MaxPayloadBytes, errBuf, clsBuf, errReader, clsReader, errStream, clsStream)
			}

			if remBuf != remReader || remBuf != remStream {
				t.Fatalf("struct limit=%d remaining mismatch: buffer=%d reader=%d stream=%d (err=%v)",
					limits.MaxPayloadBytes, remBuf, remReader, remStream, errBuf)
			}

			if errBuf != nil {
				continue
			}

			if !fuzzValuesBitEqual(valBuf, valReader) || !fuzzValuesBitEqual(valBuf, valStream) {
				t.Fatalf("struct limit=%d value mismatch: buffer=%#v reader=%#v stream=%#v",
					limits.MaxPayloadBytes, valBuf, valReader, valStream)
			}

			var (
				fastEncBuf   bytes.Buffer
				streamEncBuf bytes.Buffer
				streamDst    = &hotPathStreamWriter{buffer: &streamEncBuf}
				fastEncErr   = NewEncoder(&fastEncBuf).Encode(&valBuf)
				streamEncErr = NewEncoder(streamDst).Encode(&valBuf)
			)

			if fastEncErr != nil || streamEncErr != nil {
				t.Fatalf("struct encode error: fast=%v stream=%v", fastEncErr, streamEncErr)
			}

			if !bytes.Equal(fastEncBuf.Bytes(), streamEncBuf.Bytes()) {
				t.Fatalf("struct encode wire mismatch: fast=%d bytes stream=%d bytes", fastEncBuf.Len(), streamEncBuf.Len())
			}
		}
	})
}
