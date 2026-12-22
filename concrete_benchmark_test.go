package messagepack

import (
	"bytes"
	"fmt"
	"math"
	"testing"
)

var (
	concreteMapStringIntSink     map[string]int
	concreteMapStringUint64Sink  map[string]uint64
	concreteMapStringFloat64Sink map[string]float64
	concreteMapStringBoolSink    map[string]bool
	concreteEncoderSink          *Encoder
	concreteDecoderSink          *Decoder
)

func newConcreteInt64Compact(count int) (out []int64) {
	out = make([]int64, count)
	for index := range out {
		out[index] = int64(index%64) - 16
	}
	return out
}

func newConcreteInt64Mixed(count int) (out []int64) {
	pattern := [...]int64{0, 42, -17, -100, -1000, 1000, -100000, 100000, -1 << 50, 1 << 50}
	out = make([]int64, count)
	for index := range out {
		out[index] = pattern[index%len(pattern)]
	}
	return out
}

func newConcreteIntMixed(count int) (out []int) {
	pattern := [...]int{0, 42, -17, -100, -1000, 1000, -100000, 100000, math.MinInt / 2, math.MaxInt / 2}
	out = make([]int, count)
	for index := range out {
		out[index] = pattern[index%len(pattern)]
	}
	return out
}

func newConcreteUint64Compact(count int) (out []uint64) {
	out = make([]uint64, count)
	for index := range out {
		out[index] = uint64(index % 128)
	}
	return out
}

func newConcreteUint64Mixed(count int) (out []uint64) {
	pattern := [...]uint64{0, 42, 200, 40000, 1 << 24, 1 << 50}
	out = make([]uint64, count)
	for index := range out {
		out[index] = pattern[index%len(pattern)]
	}
	return out
}

func newConcreteFloat64Slice(count int) (out []float64) {
	out = make([]float64, count)
	for index := range out {
		out[index] = float64(index)*0.25 - 12.5
	}
	return out
}

func newConcreteBoolSlice(count int) (out []bool) {
	out = make([]bool, count)
	for index := range out {
		out[index] = index%2 == 0
	}
	return out
}

func newConcreteStringSlice(count int) (out []string) {
	out = make([]string, count)
	for index := range out {
		out[index] = fmt.Sprintf("item-%03d-payload", index)
	}
	return out
}

func newConcreteMapStringInt64(count int) (out map[string]int64) {
	out = make(map[string]int64, count)
	for index := 0; index < count; index++ {
		out[fmt.Sprintf("key-%02d", index)] = int64(index)*4096 - 1024
	}
	return out
}

func newConcreteMapStringString(count int) (out map[string]string) {
	out = make(map[string]string, count)
	for index := 0; index < count; index++ {
		out[fmt.Sprintf("key-%02d", index)] = fmt.Sprintf("item-%03d-payload", index)
	}
	return out
}

func newConcreteMapStringInt(count int) (out map[string]int) {
	out = make(map[string]int, count)
	for index := 0; index < count; index++ {
		out[fmt.Sprintf("key-%02d", index)] = index*4096 - 1024
	}
	return out
}

func newConcreteMapStringUint64(count int) (out map[string]uint64) {
	out = make(map[string]uint64, count)
	for index := 0; index < count; index++ {
		out[fmt.Sprintf("key-%02d", index)] = uint64(index)*4096 + 17
	}
	return out
}

func newConcreteMapStringFloat64(count int) (out map[string]float64) {
	out = make(map[string]float64, count)
	for index := 0; index < count; index++ {
		out[fmt.Sprintf("key-%02d", index)] = float64(index)*1.25 - 3.5
	}
	return out
}

func newConcreteMapStringBool(count int) (out map[string]bool) {
	out = make(map[string]bool, count)
	for index := 0; index < count; index++ {
		out[fmt.Sprintf("key-%02d", index)] = index%2 == 0
	}
	return out
}

func newConcreteMapStringAny(count int) (out map[string]any) {
	out = make(map[string]any, count)
	for index := 0; index < count; index++ {
		key := fmt.Sprintf("key-%02d", index)
		switch index % 7 {
		case 0:
			out[key] = fmt.Sprintf("item-%03d-payload", index)
		case 1:
			out[key] = int64(index)*4096 - 1024
		case 2:
			out[key] = index*4096 - 1024
		case 3:
			out[key] = uint64(index)*4096 + 17
		case 4:
			out[key] = float64(index)*1.25 - 3.5
		case 5:
			out[key] = index%2 == 0
		default:
			out[key] = nil
		}
	}
	return out
}

func runEncodeSliceBench(b *testing.B, value any) {
	b.Helper()

	var (
		wire    = encodeHotPathWire(b, value)
		output  bytes.Buffer
		encoder = NewEncoder(&output)
		err     error
	)

	output.Grow(len(wire))
	b.ReportAllocs()
	b.SetBytes(int64(len(wire)))
	b.ResetTimer()
	for index := 0; index < b.N; index++ {
		output.Reset()
		if err = encoder.Encode(value); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	benchmarkBytesSink = output.Bytes()
}

// BenchmarkEncodeConcreteSlice measures concrete slice encoding throughput and
// allocations using pointer arguments to avoid caller-side interface boxing.
func BenchmarkEncodeConcreteSlice(b *testing.B) {
	type testcase struct {
		name string
		run  func(b *testing.B)
	}

	var (
		int64Compact16  = newConcreteInt64Compact(16)
		int64Compact128 = newConcreteInt64Compact(128)
		int64Mixed16    = newConcreteInt64Mixed(16)
		int64Mixed128   = newConcreteInt64Mixed(128)
		intMixed16      = newConcreteIntMixed(16)
		intMixed128     = newConcreteIntMixed(128)
		uint64Compact16 = newConcreteUint64Compact(16)
		uint64Comp128   = newConcreteUint64Compact(128)
		uint64Mixed16   = newConcreteUint64Mixed(16)
		uint64Mixed128  = newConcreteUint64Mixed(128)
		float64_16      = newConcreteFloat64Slice(16)
		float64_128     = newConcreteFloat64Slice(128)
		bool16          = newConcreteBoolSlice(16)
		bool128         = newConcreteBoolSlice(128)
		string16        = newConcreteStringSlice(16)
		string128       = newConcreteStringSlice(128)
	)

	tests := []testcase{
		{name: "Int64Compact/16", run: func(b *testing.B) { runEncodeSliceBench(b, &int64Compact16) }},
		{name: "Int64Compact/128", run: func(b *testing.B) { runEncodeSliceBench(b, &int64Compact128) }},
		{name: "Int64Mixed/16", run: func(b *testing.B) { runEncodeSliceBench(b, &int64Mixed16) }},
		{name: "Int64Mixed/128", run: func(b *testing.B) { runEncodeSliceBench(b, &int64Mixed128) }},
		{
			name: "Int64Value/16",
			run: func(b *testing.B) {
				var (
					wire    = encodeHotPathWire(b, &int64Compact16)
					output  bytes.Buffer
					encoder = NewEncoder(&output)
					err     error
				)

				output.Grow(len(wire))
				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					output.Reset()
					if err = encoder.Encode(int64Compact16); err != nil {
						b.Fatal(err)
					}
				}
				b.StopTimer()
				benchmarkBytesSink = output.Bytes()
			},
		},
		{name: "IntMixed/16", run: func(b *testing.B) { runEncodeSliceBench(b, &intMixed16) }},
		{name: "IntMixed/128", run: func(b *testing.B) { runEncodeSliceBench(b, &intMixed128) }},
		{name: "Uint64Compact/16", run: func(b *testing.B) { runEncodeSliceBench(b, &uint64Compact16) }},
		{name: "Uint64Compact/128", run: func(b *testing.B) { runEncodeSliceBench(b, &uint64Comp128) }},
		{name: "Uint64Mixed/16", run: func(b *testing.B) { runEncodeSliceBench(b, &uint64Mixed16) }},
		{name: "Uint64Mixed/128", run: func(b *testing.B) { runEncodeSliceBench(b, &uint64Mixed128) }},
		{name: "Float64/16", run: func(b *testing.B) { runEncodeSliceBench(b, &float64_16) }},
		{name: "Float64/128", run: func(b *testing.B) { runEncodeSliceBench(b, &float64_128) }},
		{name: "Bool/16", run: func(b *testing.B) { runEncodeSliceBench(b, &bool16) }},
		{name: "Bool/128", run: func(b *testing.B) { runEncodeSliceBench(b, &bool128) }},
		{name: "String/16", run: func(b *testing.B) { runEncodeSliceBench(b, &string16) }},
		{name: "String/128", run: func(b *testing.B) { runEncodeSliceBench(b, &string128) }},
	}

	for _, tt := range tests {
		b.Run(tt.name, tt.run)
	}
}

// BenchmarkEncodeConcreteMap measures concrete string-key map encoding
// throughput and allocations using pointer arguments to avoid caller-side
// interface boxing.
func BenchmarkEncodeConcreteMap(b *testing.B) {
	type testcase struct {
		name  string
		value any
	}

	var (
		mapStringInt64   = newConcreteMapStringInt64(16)
		mapStringString  = newConcreteMapStringString(16)
		mapStringInt     = newConcreteMapStringInt(16)
		mapStringUint64  = newConcreteMapStringUint64(16)
		mapStringFloat64 = newConcreteMapStringFloat64(16)
		mapStringBool    = newConcreteMapStringBool(16)
		mapStringAny     = newConcreteMapStringAny(16)
	)

	tests := []testcase{
		{name: "MapStringInt64", value: &mapStringInt64},
		{name: "MapStringString", value: &mapStringString},
		{name: "MapStringInt", value: &mapStringInt},
		{name: "MapStringUint64", value: &mapStringUint64},
		{name: "MapStringFloat64", value: &mapStringFloat64},
		{name: "MapStringBool", value: &mapStringBool},
		{name: "MapStringAny", value: &mapStringAny},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			var (
				wire    = encodeHotPathWire(b, tt.value)
				output  bytes.Buffer
				encoder = NewEncoder(&output)
				err     error
			)

			output.Grow(len(wire))
			b.ReportAllocs()
			b.SetBytes(int64(len(wire)))
			b.ResetTimer()
			for index := 0; index < b.N; index++ {
				output.Reset()
				if err = encoder.Encode(tt.value); err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
			benchmarkBytesSink = output.Bytes()
		})
	}
}

// BenchmarkDecodeConcreteMap measures concrete map decoding into a reused
// destination map using a reset *bytes.Reader and reused Decoder.
func BenchmarkDecodeConcreteMap(b *testing.B) {
	type testcase struct {
		name   string
		value  any
		decode func(d *Decoder) (err error)
	}

	concreteMapStringIntSink = make(map[string]int, 16)
	concreteMapStringUint64Sink = make(map[string]uint64, 16)
	concreteMapStringFloat64Sink = make(map[string]float64, 16)
	concreteMapStringBoolSink = make(map[string]bool, 16)

	tests := []testcase{
		{
			name:  "MapStringInt",
			value: newConcreteMapStringInt(16),
			decode: func(d *Decoder) (err error) {
				return d.Decode(&concreteMapStringIntSink)
			},
		},
		{
			name:  "MapStringUint64",
			value: newConcreteMapStringUint64(16),
			decode: func(d *Decoder) (err error) {
				return d.Decode(&concreteMapStringUint64Sink)
			},
		},
		{
			name:  "MapStringFloat64",
			value: newConcreteMapStringFloat64(16),
			decode: func(d *Decoder) (err error) {
				return d.Decode(&concreteMapStringFloat64Sink)
			},
		},
		{
			name:  "MapStringBool",
			value: newConcreteMapStringBool(16),
			decode: func(d *Decoder) (err error) {
				return d.Decode(&concreteMapStringBoolSink)
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			var (
				wire    = encodeHotPathWire(b, tt.value)
				input   = bytes.NewReader(wire)
				decoder = NewDecoder(input)
				err     error
			)

			b.ReportAllocs()
			b.SetBytes(int64(len(wire)))
			b.ResetTimer()
			for index := 0; index < b.N; index++ {
				input.Reset(wire)
				if err = tt.decode(decoder); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// BenchmarkCodecResetAndClose measures Writer/Reader Reset reuse and
// Encoder/Decoder New/Close lifecycle overhead.
func BenchmarkCodecResetAndClose(b *testing.B) {
	var (
		intValue int64 = 42
		intWire        = encodeHotPathWire(b, &intValue)
		output   bytes.Buffer
		input    = bytes.NewReader(intWire)
		err      error
	)

	output.Grow(len(intWire))

	b.Run("WriterReset", func(b *testing.B) {
		var writer = NewWriter(&output)
		b.ReportAllocs()
		b.ResetTimer()
		for index := 0; index < b.N; index++ {
			output.Reset()
			writer.Reset(&output)
			if err = writer.EncodeInt64(intValue); err != nil {
				b.Fatal(err)
			}
		}
		b.StopTimer()
		benchmarkBytesSink = output.Bytes()
	})

	b.Run("ReaderReset", func(b *testing.B) {
		var reader = NewReader(input)
		b.ReportAllocs()
		b.ResetTimer()
		for index := 0; index < b.N; index++ {
			input.Reset(intWire)
			reader.Reset(input)
			if benchmarkIntSink, err = reader.DecodeInt64(); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("EncoderReuse", func(b *testing.B) {
		var encoder = NewEncoder(&output)
		b.ReportAllocs()
		b.ResetTimer()
		for index := 0; index < b.N; index++ {
			output.Reset()
			if err = encoder.Encode(&intValue); err != nil {
				b.Fatal(err)
			}
		}
		b.StopTimer()
		benchmarkBytesSink = output.Bytes()
	})

	b.Run("EncoderNewClose", func(b *testing.B) {
		b.ReportAllocs()
		b.ResetTimer()
		for index := 0; index < b.N; index++ {
			output.Reset()
			encoder := NewEncoder(&output)
			if err = encoder.Encode(&intValue); err != nil {
				b.Fatal(err)
			}

			if err = encoder.Close(); err != nil {
				b.Fatal(err)
			}

			concreteEncoderSink = encoder
		}
		b.StopTimer()
		benchmarkBytesSink = output.Bytes()
	})

	b.Run("DecoderReuse", func(b *testing.B) {
		var (
			decoder = NewDecoder(input)
			target  int64
		)

		b.ReportAllocs()
		b.ResetTimer()
		for index := 0; index < b.N; index++ {
			input.Reset(intWire)
			if err = decoder.Decode(&target); err != nil {
				b.Fatal(err)
			}
		}
		b.StopTimer()
		benchmarkIntSink = target
	})

	b.Run("DecoderNewClose", func(b *testing.B) {
		var target int64
		b.ReportAllocs()
		b.ResetTimer()
		for index := 0; index < b.N; index++ {
			input.Reset(intWire)
			decoder := NewDecoder(input)
			if err = decoder.Decode(&target); err != nil {
				b.Fatal(err)
			}

			if err = decoder.Close(); err != nil {
				b.Fatal(err)
			}

			concreteDecoderSink = decoder
		}
		b.StopTimer()
		benchmarkIntSink = target
	})
}
