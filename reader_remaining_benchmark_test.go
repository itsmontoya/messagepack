package messagepack

import (
	"bytes"
	"testing"
)

func BenchmarkReaderKnownRemainingBytes(b *testing.B) {
	data := bytes.Repeat([]byte{0x42}, 64)
	bytesReader := NewReader(bytes.NewReader(data))
	bytesBuffer := NewReader(bytes.NewBuffer(data))
	genericReader := NewReader(&readerRemainingGeneric{data: data})

	b.Run("BytesReader", func(b *testing.B) {
		var (
			remaining uint64
			known     bool
		)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			remaining, known = bytesReader.knownRemainingBytes()
		}
		benchmarkUintSink = remaining
		benchmarkBoolSink = known
	})

	b.Run("BytesBuffer", func(b *testing.B) {
		var (
			remaining uint64
			known     bool
		)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			remaining, known = bytesBuffer.knownRemainingBytes()
		}
		benchmarkUintSink = remaining
		benchmarkBoolSink = known
	})

	b.Run("Generic", func(b *testing.B) {
		var (
			remaining uint64
			known     bool
		)

		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			remaining, known = genericReader.knownRemainingBytes()
		}
		benchmarkUintSink = remaining
		benchmarkBoolSink = known
	})

	b.Run("Alternating", func(b *testing.B) {
		var (
			remaining uint64
			known     bool
		)

		readers := [2]*Reader{bytesReader, bytesBuffer}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			remaining, known = readers[i&1].knownRemainingBytes()
		}
		benchmarkUintSink = remaining
		benchmarkBoolSink = known
	})
}
