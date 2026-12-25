# MessagePack &emsp; [![GoDoc][GoDoc Badge]][GoDoc URL] [![Coverage][Coverage Badge]][Coverage URL] [![CI][CI Badge]][CI URL] [![Go Version][Go Version Badge]][Go Version URL] [![MIT licensed][License Badge]][License URL]

[GoDoc Badge]: https://pkg.go.dev/badge/github.com/itsmontoya/messagepack
[GoDoc URL]: https://pkg.go.dev/github.com/itsmontoya/messagepack
[Coverage Badge]: https://codecov.io/gh/itsmontoya/messagepack/branch/main/graph/badge.svg
[Coverage URL]: https://codecov.io/gh/itsmontoya/messagepack
[CI Badge]: https://github.com/itsmontoya/messagepack/actions/workflows/ci.yml/badge.svg
[CI URL]: https://github.com/itsmontoya/messagepack/actions/workflows/ci.yml
[Go Version Badge]: https://img.shields.io/badge/Go-1.27.3+-00ADD8?logo=go&logoColor=white
[Go Version URL]: go.mod
[License Badge]: https://img.shields.io/badge/license-MIT-blue.svg
[License URL]: LICENSE

![MessagePack billboard](billboard.webp)

A small, typed, streaming MessagePack codec for Go 1.27.3+ built exclusively on the Go standard library—with zero `unsafe` imports and no code generation.

## Highlights

- **Pure standard-library implementation**: Zero third-party runtime dependencies, zero `unsafe` conversions, zero assembly, and no external `go generate` build step.
- **Two-layer codec architecture**: High-level `Encoder` / `Decoder` combine cached reflection plans with optional `Encodee` / `Decodee` schema hooks; low-level `Writer` / `Reader` expose explicit typed MessagePack primitives and `Reset` hot-reuse over any `io.Writer` / `io.Reader`.
- **Bounded-memory streaming I/O**: Stream HTTP bodies, multi-megabyte files, and persistent message sequences via `EncodeBytesFrom` / `DecodeBytesTo` using fixed 32 KiB transfer scratch without buffering whole objects in memory.
- **Top-tier throughput & batched allocations**: Cached `reflect.Type` plans, precomputed struct wire prefixes, and batched string-slab decoding outperform reflection peers (and beat codegen `tinylib/msgp` across all 8 slice/map shootout workloads and `StreamDomainStruct` encode).

**Scope & codec boundaries:** `messagepack` supports `nil`, booleans, signed/unsigned 64-bit integers, `float32`/`float64`, strings, binary payloads, array/map headers (`uint32` counts), and bounded `Skip`. It intentionally **does not** implement MessagePack extension types (including timestamps), struct tags (reflected structs match exact exported Go field names), package-level `Marshal`/`Unmarshal` byte-slice helpers (removed in favor of `bytes.Buffer` / `bytes.NewReader`), map key sorting, internal goroutine pools, or hidden read-ahead/output buffering. See [docs/streaming-contract.md](docs/streaming-contract.md) for the complete specification.

## Install

Requires **Go 1.27.3+** ([go.mod](go.mod)).

```sh
go get [github.com/itsmontoya/messagepack](https://github.com/itsmontoya/messagepack)
```

## Quickstart

Encode and decode ordinary Go structs, slices, maps, or scalars over any `io.Writer` and `io.Reader` (including `bytes.Buffer` and `bytes.NewReader` for in-memory workflows):

```go
package main

import (
	"bytes"
	"fmt"
	"log"

	"[github.com/itsmontoya/messagepack](https://github.com/itsmontoya/messagepack)"
)

type Event struct {
	ID   uint64
	Name string
	Tags []string
}

func main() {
	var buf bytes.Buffer

	enc := messagepack.NewEncoder(&buf)
	if err := enc.Encode(Event{ID: 42, Name: "deploy", Tags: []string{"prod", "arm64"}}); err != nil {
		log.Fatal(err)
	}
	if err := enc.Close(); err != nil {
		log.Fatal(err)
	}

	var decoded Event
	dec := messagepack.NewDecoder(bytes.NewReader(buf.Bytes()))
	if err := dec.Decode(&decoded); err != nil {
		log.Fatal(err)
	}
	if err := dec.Close(); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", decoded)
}
```

## API & Documentation Map

### Codec Architecture

| Type / Interface | Layer & Lifecycle | Primary Use Case |
| :--- | :--- | :--- |
| `Encoder` (`NewEncoder(w)`) | High-level (`Encode(any)`, terminal `Close()`) | Encoding Go structs, slices, maps, scalars, or custom `Encodee` types; caches `reflect.Type` plans across instances |
| `Decoder` (`NewDecoder(r)`) | High-level (`Decode(any)`, terminal `Close()`) | Decoding into non-nil Go pointers or `Decodee` implementations with bounded recursion/visit budgets |
| `Encodee` / `Decodee` | Hook interfaces (`EncodeMessagePack(Writer)`, `DecodeMessagePack(Reader)`) | Explicit custom wire schemas taking precedence over reflection at the root and inside nested fields |
| `Writer` (`NewWriter(w)`) | Low-level typed primitives (`Reset(w)` reuse) | Direct header/scalar writes and bounded `EncodeBytesFrom` / `EncodeStringFrom` streaming transfers |
| `Reader` (`NewReader(r)`) | Low-level typed primitives (`Reset(r)` reuse, `SetLimits`) | Direct header/scalar reads, bounded `Skip`, and `DecodeBytesTo` / `DecodeStringTo` sink transfers |

*(Note: Legacy package-level `Append*` and `Read*` functions—including borrowed `ReadStringBytes`—`DecoderLimits`, and `ErrTruncated` have been removed; see the [archived slice contract](docs/poc-contract.md) and [in-memory examples](example_test.go).)*

### Specification & Engineering Reports

- **Contracts & conventions**: [docs/streaming-contract.md](docs/streaming-contract.md) (approved streaming API contract), [AGENTS.md](AGENTS.md) (AI agent scope & guidelines), and [STYLEGUIDE.md](STYLEGUIDE.md) (contributor coding conventions).
- **Reflection & decoder optimizations**: [docs/reflection-allocations.md](docs/reflection-allocations.md) (warmed struct allocation measurements) and [docs/decoder-string-optimizations.md](docs/decoder-string-optimizations.md) (warmed scalar decoding and owned-result allocations).
- **CPU & allocation profiling history**: [docs/allocation-profiling.md](docs/allocation-profiling.md), [docs/allocation-improvements.md](docs/allocation-improvements.md) (short-string and `Skip` improvements), [docs/allocation-followup.md](docs/allocation-followup.md) (≤9-byte string decode fast path), [docs/cpu-profiling.md](docs/cpu-profiling.md), and [docs/reader-cpu-optimizations.md](docs/reader-cpu-optimizations.md).
- **Streaming fuzzing & transfer evidence**: [docs/streaming-fuzzing.md](docs/streaming-fuzzing.md) (fragmented I/O, boundary, and terminal-state smoke runs), [docs/streaming-benchmarks.md](docs/streaming-benchmarks.md) (91-case payload-independent scratch measurements), plus archived PoC reports ([docs/poc-contract.md](docs/poc-contract.md), [docs/poc-fuzzing.md](docs/poc-fuzzing.md), [docs/poc-benchmarks.md](docs/poc-benchmarks.md)).

## High-Level `Encoder`, `Decoder`, Reflection & Hooks

### Reflection Rules (`Encoder` & `Decoder`)

When a value does not implement `Encodee` or `Decodee`, `Encoder` and `Decoder` use process-wide cached `reflect.Type` plans (storing field metadata, child handler links, hook eligibility, and combined wire header/key prefixes—never application values or stream state):

- **Supported Go types**: Booleans, all signed/unsigned integer widths (with overflow checks on narrow integer targets), `float32`/`float64`, `string`, `[]byte`, pointers, interfaces, fixed arrays (exact element count required), slices, comparable-key maps, structs, and named types over those kinds.
- **Struct mapping (no struct tags)**: Structs encode as MessagePack maps using exact exported Go field names in declaration order. Unexported fields are ignored, embedded structs keep their own field names, and struct tags are ignored. On decode, unknown fields are skipped via `Reader.Skip`, missing fields remain unchanged, and the last duplicate field wins.
- **Nil & `[]byte` semantics**: `[]byte` encodes as MessagePack binary (including empty binary for `[]byte(nil)`, matching `Writer.EncodeBytes`). Other `nil` slices, maps, pointers, and interfaces encode as wire `nil`. Decoding wire `nil` clears pointer, slice, map, and interface targets to `nil`; missing nested pointers are allocated automatically.
- **Slice & map capacity reuse**:
  - Reflected `[]byte` targets reuse existing backing arrays when capacity suffices (empty binary keeps capacity; wire `nil` clears to `nil`). Reusing a decode target can overwrite prior slice aliases (including partial prefixes on error)—copy bytes if retaining earlier values, and keep input buffers separate from output storage. (`Reader.DecodeBytes` always allocates fresh owned bytes.)
  - Concrete slices (e.g., `[]string`, `[]any`) reuse capacity when `cap(*dst)` fits and clear stale tail elements on shrink (`clear(*dst)` on empty arrays) for GC safety. Concrete non-nil maps run `clear(*dst)` to reuse map storage.
- **`any` (empty interface) decoding**: Populates `bool`, `uint64` (unsigned wire ints, including positive fixints), `int64` (signed wire ints), `float32`/`float64`, `string`, `[]byte`, `[]any`, `map[any]any`, or `nil`. An interface already holding a non-nil pointer decodes directly into that pointer.
- **Traversal budgets**: Fixed recursion limit of **256** calls and **1,048,576** visits per decode (including pointer/interface hops); containers grow incrementally as elements arrive rather than preallocating untrusted wire headers. Exceeding budgets returns `ErrLimitExceeded`.

### Custom Schema Hooks (`Encodee` & `Decodee`)

Hooks take priority over reflection at both the root and nested fields (including typed `nil` pointers implementing the interface):

```go
type Record struct {
	ID uint64
}

func (r Record) EncodeMessagePack(w messagepack.Writer) error {
	if err := w.EncodeMapHeader(1); err != nil {
		return err
	}
	if err := w.EncodeString("id"); err != nil {
		return err
	}
	return w.EncodeUint64(r.ID)
}

func (r *Record) DecodeMessagePack(rd messagepack.Reader) error {
	count, err := rd.DecodeMapHeader()
	if err != nil {
		return err
	}
	for range count {
		key, err := rd.DecodeString()
		if err != nil {
			return err
		}
		if key == "id" {
			if r.ID, err = rd.DecodeUint64(); err != nil {
				return err
			}
			continue
		}
		if err := rd.Skip(); err != nil {
			return err
		}
	}
	return nil
}
```

- **Shared codec state**: The by-value `Writer` or `Reader` passed into a hook shares the parent `Encoder`/`Decoder` stream, EOF state, limits (`Reader.SetLimits` may be called inside `DecodeMessagePack`), payload buffer, and failure state. Hook failures—or underlying `Reader` failures ignored by a hook—become terminal. See [encoder_example_test.go](encoder_example_test.go) and [decoder_example_test.go](decoder_example_test.go).
- **Invalid root targets**: Unsupported root kinds on `Encode` or non-pointer/nil targets on `Decode` return `ErrUnsupportedType` before performing any I/O, leaving a healthy `Encoder`/`Decoder` usable.
- **`Close()` contract**: `Encoder.Close` and `Decoder.Close` are terminal and idempotent. They release the underlying stream reference, retained `state.buffer`, and cached plan pointers, cause future calls to return `ErrClosed`, and return any stored failure. `Close` neither flushes, drains, nor closes the caller's `io.Writer` / `io.Reader`.

## Low-Level Typed Streaming (`Writer` & `Reader`)

### Typed Operations Matrix

| Wire Family | `Writer` Method | `Reader` Method | Notes |
| :--- | :--- | :--- | :--- |
| Nil | `EncodeNil()` | `DecodeNil()` | Returns `error` only |
| Boolean | `EncodeBool(bool)` | `DecodeBool()` | `(bool, error)` |
| Integers | `EncodeInt64(int64)`, `EncodeUint64(uint64)` | `DecodeInt64()`, `DecodeUint64()` | Smallest wire encoding; readers widen safely and reject sign/width overflow (`ErrOverflow`) |
| Floats | `EncodeFloat32(float32)`, `EncodeFloat64(float64)` | `DecodeFloat32()`, `DecodeFloat64()` | Exact width/bits; `DecodeFloat64` widens `float32` (NaN payload bits unspecified); `DecodeFloat32` rejects `float64`; no int↔float coercion |
| Owned string / binary | `EncodeString(string)`, `EncodeBytes([]byte)` | `DecodeString()`, `DecodeBytes()` | Distinct wire families; strings preserve raw bytes (no UTF-8 validation); `EncodeBytes(nil)` writes empty binary; empty `DecodeBytes` returns non-nil `[]byte{}` |
| Streaming source → wire | `EncodeStringFrom(length, src)`, `EncodeBytesFrom(length, src)` | — | Returns `(uint64, error)`; reads exact `length` bytes in ≤32 KiB chunks (`length == 0` allows `src == nil`) |
| Wire → streaming sink | — | `DecodeStringTo(dst)`, `DecodeBytesTo(dst)` | Returns `(uint64, error)`; requires non-nil `dst`; bypasses owned-payload and `Skip` limits |
| Container headers | `EncodeArrayHeader(uint32)`, `EncodeMapHeader(uint32)` | `DecodeArrayHeader()`, `DecodeMapHeader()` | Array = element count; Map = key/value pair count; headers do not allocate or validate children |
| Skip value | — | `Skip()` | Advances past one complete value (up to `ReaderLimits`); rejects extensions/timestamps |

See [stream_flexible_schema_test.go](stream_flexible_schema_test.go) (reordered fields + `Skip`, enforcing an application-level 16-entry map policy) and [stream_application_message_test.go](stream_application_message_test.go) (strict ordered 6-field schema).

### Streaming HTTP Response Bodies (`DecodeBytesTo`)

Stream a binary payload directly from an HTTP response into a destination `io.Writer` using bounded 32 KiB codec scratch (caller owns context deadlines and `Body.Close()`):

```go
func FetchBinary(ctx context.Context, client *http.Client, url string, dst io.Writer) (n uint64, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("fetch binary: %w", err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close response body: %w", closeErr))
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("fetch binary: HTTP %s", resp.Status)
	}

	return messagepack.NewReader(resp.Body).DecodeBytesTo(dst)
}
```

For mixed structured responses, read the map/array header first, decode small metadata fields with typed calls, and stream large blobs via `DecodeBytesTo` / `DecodeStringTo`—demonstrated in `ExampleReader_httpResponse` ([stream_example_test.go](stream_example_test.go)) and [stream_http_integration_test.go](stream_http_integration_test.go).

### Incremental File & Dataset Writing (`EncodeBytesFrom`)

Write large sequences and known-length binary streams incrementally without materializing the dataset in memory (wrap files in `bufio.Writer` and check `Flush` + `Close` explicitly):

```go
func WriteDataset(path string, count uint32, length uint64, src io.Reader) (err error) {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create dataset: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close dataset: %w", closeErr))
		}
	}()

	buffered := bufio.NewWriter(file)
	w := messagepack.NewWriter(buffered)

	if err = w.EncodeArrayHeader(2); err != nil {
		return err
	}
	if err = w.EncodeArrayHeader(count); err != nil {
		return err
	}
	for i := uint64(0); i < uint64(count); i++ {
		if err = w.EncodeUint64(i); err != nil {
			return err
		}
	}
	if _, err = w.EncodeBytesFrom(length, src); err != nil {
		return err
	}
	if err = buffered.Flush(); err != nil {
		return fmt.Errorf("flush dataset: %w", err)
	}
	return nil
}
```

See `ExampleWriter_file` in [stream_example_test.go](stream_example_test.go) and [stream_file_workflow_test.go](stream_file_workflow_test.go) (100,000 integers + 8 MiB payload).

## Limits, Memory Bounds & Stream Framing

### Wire Lengths & `ReaderLimits`

MessagePack prefixes payloads and containers with at most `uint32` max (`4,294,967,295`) bytes or items—even though transfer arguments and byte counters use `uint64` (compute map child counts with wide math such as `uint64(count) * 2`). Unknown-length streams require an application chunk framing schema; the codec never spools or seeks backward.

Transfer scratch (`*From` / `*To`) is bounded at **32 KiB** and `Skip` uses at most **256** container frames. Owned reads (`DecodeString`, `DecodeBytes`) allocate proportionally to the accepted wire length (reusing ≤32 KiB string staging after warm-up) and enforce `Reader.SetLimits`:

| `ReaderLimits` Field | Default (when `0`) | Maximum Allowed | Scope |
| :--- | :--- | :--- | :--- |
| `MaxPayloadBytes` | `16 MiB` | `math.MaxUint32` (also checked against platform `int`) | Each owned `DecodeString` / `DecodeBytes` allocation |
| `MaxSkipDepth` | `64` | `256` (including empty containers) | Nested container depth during `Skip` |
| `MaxSkipValues` | `1,048,576` | Configurable finite count | Values visited per `Skip` call (root, containers, map keys & values) |
| `MaxSkipBytes` | `64 MiB` | Configurable finite byte budget | Total wire bytes consumed per `Skip` call (including tags/headers) |

Zero fields in `SetLimits` always select finite defaults (e.g., `rd.SetLimits(messagepack.ReaderLimits{MaxPayloadBytes: 1024})` caps owned payloads at 1 KiB while keeping default `Skip` budgets). `SetLimits` applies atomically and leaves active limits unchanged on error.

### Buffering, Framing & Persistent Streams

- **Zero hidden buffering**: Neither `Reader` nor `Writer` performs read-ahead, output buffering, flushing, or stream closing. When wrapping streams in `bufio.Reader` / `bufio.Writer`, continue using that same wrapper for subsequent reads or trailing-byte checks.
- **Persistent sequences vs. single-message frames**:
  - Low-level typed calls do not track application-schema completeness (`io.EOF` before a required child is still `io.EOF` at the `Reader` boundary, so custom schema decoders should translate mid-object EOF to `io.ErrUnexpectedEOF`; `Skip` and `Decoder.Decode` enforce child completeness automatically).
  - On persistent streams, process complete messages consecutively without waiting for connection EOF; `io.EOF` before the next root cleanly ends the sequence.
  - For strict single-message payloads inside a finite body/frame, verify no trailing bytes remain (e.g., `bufioReader.Peek(1)` returning `io.EOF`). See [stream_boundary_workflow_test.go](stream_boundary_workflow_test.go).

## Error Semantics, Terminal State & Reuse

Match codec sentinels and standard I/O errors with `errors.Is` (error strings are not part of the contract):

| Error | Condition |
| :--- | :--- |
| `io.EOF` | Clean EOF before reading the first byte of a new value |
| `io.ErrUnexpectedEOF` | Truncated header, scalar, payload, `Encode*From` source, or `Skip` / reflected child |
| `ErrInvalidFormat` | Reserved MessagePack wire byte `0xc1` |
| `ErrUnsupportedType` | Wire extension tag (including timestamps), unsupported Go kind, or invalid `Decode` target |
| `ErrTypeMismatch` | Valid MessagePack wire type incompatible with the requested typed call or Go destination |
| `ErrOverflow` | Integer narrowing overflow, encode length above `uint32`, or owned payload length above `int` |
| `ErrLimitExceeded` | `ReaderLimits` cap/budget or reflection depth/visit limit exceeded |
| `ErrUninitialized` | Operation on a zero-value codec or `New*(nil)` prior to `Reset` |
| `ErrClosed` | `Encode` or `Decode` called after `Close()` |
| `ErrInvalidArgument` | Out-of-range `ReaderLimits` or `nil` transfer sink/source where required |

- **Precedence & transfer counts**: Once a tag is read, `0xc1` / extension classification precedes `ErrTypeMismatch` (consuming only that tag); incomplete integer bytes precede `ErrOverflow`; payload cap checks fail before allocation. Transfer methods (`*From` / `*To`) return **payload bytes accepted by the destination** (excluding headers, including bytes written prior to an error; destination errors take precedence if both ends fail simultaneously). Short `nil`-error writes yield `io.ErrShortWrite`; 100 consecutive `(0, nil)` reads yield `io.ErrNoProgress`. Read bytes accompanied by `io.EOF` succeed if complete and latch `io.EOF` for the next call.
- **Terminal vs. nonterminal errors**: Any I/O error, consumed wire decode error, or clean `io.EOF` is **terminal**—subsequent value calls immediately return the stored error without performing I/O (`SetLimits` does not clear terminal errors). Pre-I/O argument validation, `ErrUnsupportedType` root checks, and encode-length overflow errors leave a healthy codec usable.
- **`Writer.Reset` / `Reader.Reset` vs. `Close`**: `Writer.Reset(w)` and `Reader.Reset(r)` clear terminal errors/latched EOF and swap streams while preserving `ReaderLimits` and internal scratch buffers (`Reset` does not rewind or drain partial wire frames). Value copies of an initialized `Writer` or `Reader` share underlying state and buffers (`Reset` on one affects copies). Never copy an `Encoder` or `Decoder` after first use, and synchronize any concurrent access externally.

## Benchmarks

### Internal Suite (`darwin/arm64`, Apple M3, Go 1.27.3)

Reproduce with:

```sh
go test -run=^$ -bench=. -benchmem -benchtime=200ms -count=5 ./...
```

Across Pass 3 optimizations (`benchstat`, `n=5`, `p=0.008`), batched concrete slice encoding into `bytes.Buffer` reduced latency by **43.21%–88.06%**, and batched cursor decoding for concrete string maps reduced latency by **25.85%–36.08%**:

| Benchmark | `ns/op` | Throughput | `B/op` | `allocs/op` |
| :--- | ---: | ---: | ---: | ---: |
| `HotPathPrimitives/FixIntPos/Decode` | 5.35 | 178.3 MiB/s | 0 | 0 |
| `HotPathPrimitives/Bool/Encode` | 3.74 | 255.1 MiB/s | 0 | 0 |
| `HotPathStringsBytes/FixStr24B/Encode` | 5.88 | 3.96 GiB/s | 0 | 0 |
| `HotPathStringsBytes/Str8_128B/DecodeReset` | 30.15 | 4.02 GiB/s | 128 | 1 |
| `AllocationSkip/String10/Unbuffered/New` | 62.43 | 168.0 MiB/s | 120 | 2 |
| `ReflectionStruct/Scalars/Decode` | 110.2 | 302.8 MiB/s | 0 | 0 |
| `ReflectionStruct/Mixed/Decode` | 217.6 | 263.0 MiB/s | 3 | 1 |
| `HotPathComposites/SliceInt64/DecodeReset` | 199.7 | 921.8 MiB/s | 0 | 0 |
| `HotPathComposites/SliceString/DecodeReset` | 370.1 | 1.30 GiB/s | 512 | 32 |
| `HotPathComposites/MapStringAny/EncodeReset` | 288.4 | 453.0 MiB/s | 0 | 0 |
| `HotPathComposites/MapStringInt64/DecodeReset` | 358.3 | 433.9 MiB/s | 128 | 16 |
| `HotPathComposites/StructDomain/DecodeReset` | 339.0 | 652.7 MiB/s | 72 | 7 |
| `HotPathStreamingIO/StructDomain/Decode` | 434.5 | 509.2 MiB/s | 72 | 7 |
| `StreamMessage/Decode/Buffered4KiB/Reset` | 262.8 | 206.9 MiB/s | 40 | 8 |

*(Synthetic in-memory and streaming endpoints at `200ms` sample targets; results vary by CPU, Go version, and payload shape.)*

### Cross-Library Shootout (`messagepack-shootout v0.6.0`)

5-run medians (`-count=5`, `go1.27.3`, Apple M3 `darwin/arm64`) from [`github.com/itsmontoya/messagepack-shootout`](https://github.com/itsmontoya/messagepack-shootout) `v0.6.0` comparing `messagepack` `v0.8.0` against `vmihailenco/msgpack/v5` (`v5.4.1`), `shamaton/msgpack/v2` (`v2.4.6`), `ugorji/go/codec` (`v1.3.2`), and `tinylib/msgp` (`v1.6.5`, codegen + `unsafe`). Cells report `ns/op (B/op, allocs/op)` with row winners in **bold**:

| Workload | `itsmontoya` (Reflect) | `itsmontoya` (Typed) | `vmihailenco/v5` | `shamaton/v2` | `ugorji/codec` | `tinylib/msgp` |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SmallStruct` Encode | 49.10 (0 B, 0) | 45.98 (0 B, 0) | 137.40 (0 B, 0) | 141.90 (144 B, 2) | 91.57 (0 B, 0) | **31.47 (0 B, 0)** |
| `SmallStruct` Decode | 83.14 (40 B, 2) | 94.94 (40 B, 2) | 261.20 (40 B, 2) | 128.30 (72 B, 3) | 174.80 (40 B, 2) | **46.08 (40 B, 2)** |
| `DomainStruct` Encode | 94.12 (0 B, 0) | 90.68 (0 B, 0) | 286.90 (24 B, 1) | 293.80 (272 B, 4) | 169.80 (0 B, 0) | **66.54 (0 B, 0)** |
| `DomainStruct` Decode | 174.90 (80 B, 3) | 204.20 (80 B, 7) | 520.80 (80 B, 7) | 295.10 (216 B, 10) | 356.50 (80 B, 7) | **118.50 (80 B, 7)** |
| `Stream DomainStruct` Encode | 98.91 (0 B, 0) | **92.60 (0 B, 0)** | 815.90 (46 B, 23) | 281.60 (72 B, 2) | 251.80 (0 B, 0) | 108.20 (0 B, 0) |
| `Stream DomainStruct` Decode | 277.70 (80 B, 3) | 319.40 (80 B, 7) | 550.30 (80 B, 7) | 695.10 (328 B, 26) | 630.80 (638 B, 7) | **212.30 (80 B, 7)** |
| `[]int64` (128) Encode | **198.90 (24 B, 1)** | — | 1914.00 (24 B, 1) | 643.80 (712 B, 3) | 613.50 (24 B, 1) | 275.30 (0 B, 0) |
| `[]int64` (128) Decode | **223.70 (0 B, 0)** | — | 3168.00 (24 B, 1) | 552.50 (1080 B, 3) | 486.90 (0 B, 0) | 257.60 (0 B, 0) |
| `[]string` (64) Encode | **153.10 (24 B, 1)** | — | 381.30 (24 B, 1) | 317.50 (1608 B, 3) | 370.50 (24 B, 1) | 173.30 (0 B, 0) |
| `[]string` (64) Decode | **458.60 (1408 B, 1)** | — | 1140.00 (1536 B, 64) | 814.60 (2744 B, 67) | 901.80 (1536 B, 64) | 578.50 (1536 B, 64) |
| `map[string]int64` (32) Encode | **322.70 (0 B, 0)** | — | 1951.00 (768 B, 64) | 655.30 (528 B, 2) | 639.20 (96 B, 1) | 338.80 (0 B, 0) |
| `map[string]int64` (32) Decode | **592.20 (288 B, 1)** | — | 3219.00 (1280 B, 96) | 926.40 (2424 B, 37) | 1387.00 (512 B, 32) | 707.80 (512 B, 32) |
| `map[string]any` (16) Encode | **206.70 (0 B, 0)** | — | 361.00 (0 B, 0) | 1428.00 (2192 B, 40) | 277.80 (0 B, 0) | 229.70 (0 B, 0) |
| `map[string]any` (16) Decode | **425.40 (232 B, 10)** | — | 816.80 (1480 B, 33) | 1558.00 (784 B, 62) | 1605.00 (320 B, 36) | 502.30 (272 B, 29) |

Key takeaways (`v0.8.0`):

- **Sub-50 ns reflection encode & wins all 8 slice/map workloads + `StreamDomainStruct` Encode**: `itsmontoya` (Reflect) encodes `SmallStruct` in `49.10 ns/op` (`0 allocs/op`) and leads all 8 slice & map encode/decode workloads plus `StreamDomainStruct` Encode (`92.60 ns/op` typed, `98.91 ns/op` reflected vs. `108.20 ns/op` for `tinylib/msgp`).
- **Cached reflection beats manual typed hooks on struct decode**: `itsmontoya` (Reflect) outperforms `itsmontoya` (Typed) across `SmallStruct` (`83.14` vs. `94.94 ns/op`), `DomainStruct` (`174.90` vs. `204.20 ns/op`, `3` vs. `7` allocs), and `StreamDomainStruct` (`277.70` vs. `319.40 ns/op`, `3` vs. `7` allocs).
- **1-alloc string-slab decoding**: `[]string` (64) decodes in **1 allocation** (`1408 B/op`, `458.60 ns/op`) and `map[string]int64` (32) decodes in **1 allocation** (`288 B/op`, `592.20 ns/op`), compared to `64` and `32` allocations respectively in `vmihailenco/v5`, `ugorji/codec`, and `tinylib/msgp`.
- **Methodology notes**: Buffers, codecs, and destinations are prewarmed outside the timed loop. Streaming rows wrap `io.Discard`/`*bytes.Buffer` and `*bytes.Reader` in opaque `io.Writer`/`io.Reader` adapters (`shamaton/v2` uses `MarshalWrite`/`UnmarshalRead`). Passing `[]int64` or `[]string` by value to `Encode(any)` accounts for the single `24 B / 1 alloc` slice-header interface box.

## Verification & Development

Standard verification commands:

```sh
go build ./...
go test ./...
go vet ./...
go test -run '^Example' -v ./...
go test -race ./...
```

*(Note on platform verification: bounded 30s+ fuzz runs in [docs/streaming-fuzzing.md](docs/streaming-fuzzing.md) and 91-case transfer benchmarks in [docs/streaming-benchmarks.md](docs/streaming-benchmarks.md) were recorded on November 1–2, 2026; `linux/386` tests were cross-compiled only, without runtime execution on a 32-bit host.)*

[AGENTS.md](AGENTS.md) permits AI assistance with production code, refactoring, documentation, and tests within the requested scope while human maintainers guide design and review. Follow [STYLEGUIDE.md](STYLEGUIDE.md) for all contributions.

Licensed under the [MIT License](LICENSE).

![MessagePack footer](footer.webp)