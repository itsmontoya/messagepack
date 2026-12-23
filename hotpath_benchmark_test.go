package messagepack

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
)

var (
	hotPathSliceStringSink    []string
	hotPathSliceInt64Sink     []int64
	hotPathMapStringInt64Sink map[string]int64
	hotPathMapStringAnySink   map[string]any
	hotPathStructDomainSink   hotPathDomainRecord
)

type hotPathDomainMeta struct {
	Source  string
	Region  string
	Version uint64
}

type hotPathDomainRecord struct {
	ID      uint64
	Delta   int64
	Name    string
	Score   float64
	Active  bool
	Tags    []string
	Meta    hotPathDomainMeta
	Payload []byte
}

// hotPathStreamWriter hides *bytes.Buffer behind a plain io.Writer.
type hotPathStreamWriter struct {
	buffer *bytes.Buffer
}

func (w *hotPathStreamWriter) Write(data []byte) (n int, err error) {
	return w.buffer.Write(data)
}

func (w *hotPathStreamWriter) reset() {
	w.buffer.Reset()
}

// hotPathStreamReader hides *bytes.Reader behind a plain io.Reader.
type hotPathStreamReader struct {
	data   []byte
	offset int
}

func (r *hotPathStreamReader) Read(dst []byte) (n int, err error) {
	if r.offset >= len(r.data) {
		return 0, io.EOF
	}

	n = copy(dst, r.data[r.offset:])
	r.offset += n
	return n, nil
}

func (r *hotPathStreamReader) reset() {
	r.offset = 0
}

func newHotPathDomainRecord() (out hotPathDomainRecord) {
	return hotPathDomainRecord{
		ID:     1<<40 | 77,
		Delta:  -123456,
		Name:   "event.order.created",
		Score:  98.625,
		Active: true,
		Tags:   []string{"prod", "us-west", "v2", "billing"},
		Meta: hotPathDomainMeta{
			Source:  "checkout-service",
			Region:  "us-west-2",
			Version: 14,
		},
		Payload: bytes.Repeat([]byte{0x42}, 64),
	}
}

func newHotPathSliceString(count int) (out []string) {
	out = make([]string, count)
	for index := range out {
		out[index] = fmt.Sprintf("item-%02d-payload", index)
	}
	return out
}

func newHotPathSliceInt64(count int) (out []int64) {
	out = make([]int64, count)
	for index := range out {
		out[index] = int64(index)*1000 - 32000
	}
	return out
}

func newHotPathMapStringInt64(count int) (out map[string]int64) {
	out = make(map[string]int64, count)
	for index := 0; index < count; index++ {
		out[fmt.Sprintf("key-%02d", index)] = int64(index)*4096 - 1024
	}
	return out
}

func newHotPathMapStringAny() (out map[string]any) {
	out = map[string]any{
		"s0": "alpha",
		"s1": "bravo-charlie",
		"s2": "delta",
		"s3": "echo-foxtrot",
		"i0": int64(42),
		"i1": int64(-17),
		"i2": int64(-100000),
		"i3": int64(1 << 40),
		"u0": uint64(200),
		"u1": uint64(40000),
		"u2": uint64(1 << 24),
		"f0": float64(3.141592653589793),
		"f1": float64(-0.125),
		"b0": true,
		"b1": false,
		"n0": nil,
	}
	return out
}

func encodeHotPathWire(b *testing.B, value any) (wire []byte) {
	b.Helper()

	var (
		output bytes.Buffer
		err    error
	)

	if err = NewEncoder(&output).Encode(value); err != nil {
		b.Fatal(err)
	}

	return output.Bytes()
}

// BenchmarkHotPathPrimitives measures Writer and Reader primitive hot paths with Reset reuse.
func BenchmarkHotPathPrimitives(b *testing.B) {
	type testcase struct {
		name   string
		encode func(w *Writer) (err error)
		decode func(r *Reader) (err error)
	}

	tests := []testcase{
		{
			name:   "FixIntPos",
			encode: func(w *Writer) (err error) { return w.EncodeInt64(42) },
			decode: func(r *Reader) (err error) {
				benchmarkIntSink, err = r.DecodeInt64()
				return err
			},
		},
		{
			name:   "FixIntNeg",
			encode: func(w *Writer) (err error) { return w.EncodeInt64(-17) },
			decode: func(r *Reader) (err error) {
				benchmarkIntSink, err = r.DecodeInt64()
				return err
			},
		},
		{
			name:   "Int8",
			encode: func(w *Writer) (err error) { return w.EncodeInt64(-100) },
			decode: func(r *Reader) (err error) {
				benchmarkIntSink, err = r.DecodeInt64()
				return err
			},
		},
		{
			name:   "Int16",
			encode: func(w *Writer) (err error) { return w.EncodeInt64(-1000) },
			decode: func(r *Reader) (err error) {
				benchmarkIntSink, err = r.DecodeInt64()
				return err
			},
		},
		{
			name:   "Int32",
			encode: func(w *Writer) (err error) { return w.EncodeInt64(-100000) },
			decode: func(r *Reader) (err error) {
				benchmarkIntSink, err = r.DecodeInt64()
				return err
			},
		},
		{
			name:   "Int64",
			encode: func(w *Writer) (err error) { return w.EncodeInt64(-1 << 50) },
			decode: func(r *Reader) (err error) {
				benchmarkIntSink, err = r.DecodeInt64()
				return err
			},
		},
		{
			name:   "Uint8",
			encode: func(w *Writer) (err error) { return w.EncodeUint64(200) },
			decode: func(r *Reader) (err error) {
				benchmarkUintSink, err = r.DecodeUint64()
				return err
			},
		},
		{
			name:   "Uint16",
			encode: func(w *Writer) (err error) { return w.EncodeUint64(40000) },
			decode: func(r *Reader) (err error) {
				benchmarkUintSink, err = r.DecodeUint64()
				return err
			},
		},
		{
			name:   "Uint32",
			encode: func(w *Writer) (err error) { return w.EncodeUint64(1 << 24) },
			decode: func(r *Reader) (err error) {
				benchmarkUintSink, err = r.DecodeUint64()
				return err
			},
		},
		{
			name:   "Uint64",
			encode: func(w *Writer) (err error) { return w.EncodeUint64(1 << 50) },
			decode: func(r *Reader) (err error) {
				benchmarkUintSink, err = r.DecodeUint64()
				return err
			},
		},
		{
			name:   "Float64",
			encode: func(w *Writer) (err error) { return w.EncodeFloat64(3.141592653589793) },
			decode: func(r *Reader) (err error) {
				benchmarkFloat64Sink, err = r.DecodeFloat64()
				return err
			},
		},
		{
			name:   "Bool",
			encode: func(w *Writer) (err error) { return w.EncodeBool(true) },
			decode: func(r *Reader) (err error) {
				benchmarkBoolSink, err = r.DecodeBool()
				return err
			},
		},
		{
			name:   "Nil",
			encode: func(w *Writer) (err error) { return w.EncodeNil() },
			decode: func(r *Reader) (err error) { return r.DecodeNil() },
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			var (
				wireBuffer bytes.Buffer
				writer     = NewWriter(&wireBuffer)
				err        error
			)

			if err = tt.encode(writer); err != nil {
				b.Fatal(err)
			}

			wire := wireBuffer.Bytes()
			b.Run("Encode", func(b *testing.B) {
				var output bytes.Buffer
				output.Grow(len(wire))
				writer.Reset(&output)
				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					output.Reset()
					writer.Reset(&output)
					if err = tt.encode(writer); err != nil {
						b.Fatal(err)
					}
				}
				b.StopTimer()
				benchmarkBytesSink = output.Bytes()
			})

			b.Run("Decode", func(b *testing.B) {
				var (
					input  = bytes.NewReader(wire)
					reader = NewReader(input)
				)

				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					input.Reset(wire)
					reader.Reset(input)
					if err = tt.decode(reader); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

// BenchmarkHotPathStringsBytes measures string and binary encoding and decoding
// for both reused (Reset) and freshly constructed (New) Readers.
func BenchmarkHotPathStringsBytes(b *testing.B) {
	type testcase struct {
		name   string
		encode func(w *Writer) (err error)
		decode func(r *Reader) (err error)
	}

	var (
		fixStr24   = strings.Repeat("a", 24)
		str8_128   = strings.Repeat("b", 128)
		bin16_4KiB = bytes.Repeat([]byte{0x5a}, 4096)
	)

	tests := []testcase{
		{
			name:   "FixStr24B",
			encode: func(w *Writer) (err error) { return w.EncodeString(fixStr24) },
			decode: func(r *Reader) (err error) {
				benchmarkStringSink, err = r.DecodeString()
				return err
			},
		},
		{
			name:   "Str8_128B",
			encode: func(w *Writer) (err error) { return w.EncodeString(str8_128) },
			decode: func(r *Reader) (err error) {
				benchmarkStringSink, err = r.DecodeString()
				return err
			},
		},
		{
			name:   "Bin16_4KiB",
			encode: func(w *Writer) (err error) { return w.EncodeBytes(bin16_4KiB) },
			decode: func(r *Reader) (err error) {
				benchmarkBytesSink, err = r.DecodeBytes()
				return err
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			var (
				wireBuffer bytes.Buffer
				writer     = NewWriter(&wireBuffer)
				err        error
			)

			if err = tt.encode(writer); err != nil {
				b.Fatal(err)
			}

			wire := wireBuffer.Bytes()
			b.Run("Encode", func(b *testing.B) {
				var output bytes.Buffer
				output.Grow(len(wire))
				writer.Reset(&output)
				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					output.Reset()
					writer.Reset(&output)
					if err = tt.encode(writer); err != nil {
						b.Fatal(err)
					}
				}
				b.StopTimer()
				benchmarkBytesSink = output.Bytes()
			})

			b.Run("DecodeReset", func(b *testing.B) {
				var (
					input  = bytes.NewReader(wire)
					reader = NewReader(input)
				)

				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					input.Reset(wire)
					reader.Reset(input)
					if err = tt.decode(reader); err != nil {
						b.Fatal(err)
					}
				}
			})

			b.Run("DecodeNew", func(b *testing.B) {
				var input = bytes.NewReader(wire)
				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					input.Reset(wire)
					reader := NewReader(input)
					if err = tt.decode(reader); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

// BenchmarkHotPathComposites measures reflection Encoder/Decoder throughput
// for both reused instances and cold New construction.
func BenchmarkHotPathComposites(b *testing.B) {
	type testcase struct {
		name   string
		value  any
		decode func(d *Decoder) (err error)
	}

	var (
		sliceString    = newHotPathSliceString(32)
		sliceInt64     = newHotPathSliceInt64(64)
		mapStringInt64 = newHotPathMapStringInt64(16)
		mapStringAny   = newHotPathMapStringAny()
		structDomain   = newHotPathDomainRecord()
	)

	tests := []testcase{
		{
			name:  "SliceString",
			value: sliceString,
			decode: func(d *Decoder) (err error) {
				return d.Decode(&hotPathSliceStringSink)
			},
		},
		{
			name:  "SliceInt64",
			value: sliceInt64,
			decode: func(d *Decoder) (err error) {
				return d.Decode(&hotPathSliceInt64Sink)
			},
		},
		{
			name:  "MapStringInt64",
			value: mapStringInt64,
			decode: func(d *Decoder) (err error) {
				return d.Decode(&hotPathMapStringInt64Sink)
			},
		},
		{
			name:  "MapStringAny",
			value: mapStringAny,
			decode: func(d *Decoder) (err error) {
				return d.Decode(&hotPathMapStringAnySink)
			},
		},
		{
			name:  "StructDomain",
			value: &structDomain,
			decode: func(d *Decoder) (err error) {
				return d.Decode(&hotPathStructDomainSink)
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			var (
				wire = encodeHotPathWire(b, tt.value)
				err  error
			)

			b.Run("EncodeReset", func(b *testing.B) {
				var output bytes.Buffer
				output.Grow(len(wire))
				encoder := NewEncoder(&output)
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

			b.Run("EncodeNew", func(b *testing.B) {
				var output bytes.Buffer
				output.Grow(len(wire))
				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					output.Reset()
					encoder := NewEncoder(&output)
					if err = encoder.Encode(tt.value); err != nil {
						b.Fatal(err)
					}
				}
				b.StopTimer()
				benchmarkBytesSink = output.Bytes()
			})

			b.Run("DecodeReset", func(b *testing.B) {
				var (
					input   = bytes.NewReader(wire)
					decoder = NewDecoder(input)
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

			b.Run("DecodeNew", func(b *testing.B) {
				var input = bytes.NewReader(wire)
				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					input.Reset(wire)
					decoder := NewDecoder(input)
					if err = tt.decode(decoder); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

// BenchmarkHotPathStreamingIO forces pure io.Writer and io.Reader paths by wrapping
// buffers behind opaque streaming types.
func BenchmarkHotPathStreamingIO(b *testing.B) {
	type testcase struct {
		name      string
		newEncode func(dst io.Writer) func() (err error)
		newDecode func(src io.Reader) func() (err error)
	}

	var (
		structDomain   = newHotPathDomainRecord()
		mapStringInt64 = newHotPathMapStringInt64(16)
		mapStringAny   = newHotPathMapStringAny()
		str8_128       = strings.Repeat("s", 128)
		bin16_4KiB     = bytes.Repeat([]byte{0xa5}, 4096)
	)

	tests := []testcase{
		{
			name: "StructDomain",
			newEncode: func(dst io.Writer) func() (err error) {
				encoder := NewEncoder(dst)
				return func() (err error) {
					return encoder.Encode(&structDomain)
				}
			},
			newDecode: func(src io.Reader) func() (err error) {
				decoder := NewDecoder(src)
				return func() (err error) {
					return decoder.Decode(&hotPathStructDomainSink)
				}
			},
		},
		{
			name: "MapStringInt64",
			newEncode: func(dst io.Writer) func() (err error) {
				encoder := NewEncoder(dst)
				return func() (err error) {
					return encoder.Encode(&mapStringInt64)
				}
			},
			newDecode: func(src io.Reader) func() (err error) {
				decoder := NewDecoder(src)
				return func() (err error) {
					return decoder.Decode(&hotPathMapStringInt64Sink)
				}
			},
		},
		{
			name: "MapStringAny",
			newEncode: func(dst io.Writer) func() (err error) {
				encoder := NewEncoder(dst)
				return func() (err error) {
					return encoder.Encode(&mapStringAny)
				}
			},
			newDecode: func(src io.Reader) func() (err error) {
				decoder := NewDecoder(src)
				return func() (err error) {
					return decoder.Decode(&hotPathMapStringAnySink)
				}
			},
		},
		{
			name: "Str8_128B",
			newEncode: func(dst io.Writer) func() (err error) {
				writer := NewWriter(dst)
				return func() (err error) {
					return writer.EncodeString(str8_128)
				}
			},
			newDecode: func(src io.Reader) func() (err error) {
				reader := NewReader(src)
				return func() (err error) {
					benchmarkStringSink, err = reader.DecodeString()
					return err
				}
			},
		},
		{
			name: "Bin16_4KiB",
			newEncode: func(dst io.Writer) func() (err error) {
				writer := NewWriter(dst)
				return func() (err error) {
					return writer.EncodeBytes(bin16_4KiB)
				}
			},
			newDecode: func(src io.Reader) func() (err error) {
				reader := NewReader(src)
				return func() (err error) {
					benchmarkBytesSink, err = reader.DecodeBytes()
					return err
				}
			},
		},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			var (
				wireBuffer bytes.Buffer
				err        error
			)

			if err = tt.newEncode(&wireBuffer)(); err != nil {
				b.Fatal(err)
			}

			wire := wireBuffer.Bytes()
			b.Run("Encode", func(b *testing.B) {
				var (
					output bytes.Buffer
					dst    = hotPathStreamWriter{buffer: &output}
					encode = tt.newEncode(&dst)
				)

				output.Grow(len(wire))
				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					dst.reset()
					if err = encode(); err != nil {
						b.Fatal(err)
					}
				}
				b.StopTimer()
				benchmarkBytesSink = output.Bytes()
			})

			b.Run("Decode", func(b *testing.B) {
				var (
					src    = hotPathStreamReader{data: wire}
					decode = tt.newDecode(&src)
				)

				b.ReportAllocs()
				b.SetBytes(int64(len(wire)))
				b.ResetTimer()
				for index := 0; index < b.N; index++ {
					src.reset()
					if err = decode(); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}
