package messagepack

import (
	"bytes"
	"encoding/binary"
	"math"
	"reflect"
)

// reflectedDecoder materializes one value within finite traversal and payload limits.
type reflectedDecoder struct {
	reader          Reader
	remainingVisits uint64
	started         bool
	lastType        reflect.Type
	lastPlan        *reflectionPlan
}

func (d *reflectedDecoder) lookupPlan(typ reflect.Type) (plan *reflectionPlan) {
	if d.lastType == typ {
		return d.lastPlan
	}

	plan = lookupReflectionPlan(typ)
	d.lastType = typ
	d.lastPlan = plan
	return plan
}

func (d *reflectedDecoder) decodeConcrete(value any) (handled bool, supported bool, err error) {
	switch dst := value.(type) {
	case *bool:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded bool
		if decoded, err = d.reader.DecodeBool(); err != nil {
			return true, true, err
		}

		d.started = true
		*dst = decoded
		return true, true, nil
	case *int:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded int64
		if decoded, err = d.reader.DecodeInt64(); err != nil {
			return true, true, err
		}

		d.started = true
		if int64(int(decoded)) != decoded {
			return true, true, d.reader.fail(ErrOverflow)
		}

		*dst = int(decoded)
		return true, true, nil
	case *int8:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded int64
		if decoded, err = d.reader.DecodeInt64(); err != nil {
			return true, true, err
		}

		d.started = true
		if decoded < math.MinInt8 || decoded > math.MaxInt8 {
			return true, true, d.reader.fail(ErrOverflow)
		}

		*dst = int8(decoded)
		return true, true, nil
	case *int16:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded int64
		if decoded, err = d.reader.DecodeInt64(); err != nil {
			return true, true, err
		}

		d.started = true
		if decoded < math.MinInt16 || decoded > math.MaxInt16 {
			return true, true, d.reader.fail(ErrOverflow)
		}

		*dst = int16(decoded)
		return true, true, nil
	case *int32:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded int64
		if decoded, err = d.reader.DecodeInt64(); err != nil {
			return true, true, err
		}

		d.started = true
		if decoded < math.MinInt32 || decoded > math.MaxInt32 {
			return true, true, d.reader.fail(ErrOverflow)
		}

		*dst = int32(decoded)
		return true, true, nil
	case *int64:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded int64
		if decoded, err = d.reader.DecodeInt64(); err != nil {
			return true, true, err
		}

		d.started = true
		*dst = decoded
		return true, true, nil
	case *uint:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return true, true, err
		}

		d.started = true
		if uint64(uint(decoded)) != decoded {
			return true, true, d.reader.fail(ErrOverflow)
		}

		*dst = uint(decoded)
		return true, true, nil
	case *uint8:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return true, true, err
		}

		d.started = true
		if decoded > math.MaxUint8 {
			return true, true, d.reader.fail(ErrOverflow)
		}

		*dst = uint8(decoded)
		return true, true, nil
	case *uint16:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return true, true, err
		}

		d.started = true
		if decoded > math.MaxUint16 {
			return true, true, d.reader.fail(ErrOverflow)
		}

		*dst = uint16(decoded)
		return true, true, nil
	case *uint32:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return true, true, err
		}

		d.started = true
		if decoded > math.MaxUint32 {
			return true, true, d.reader.fail(ErrOverflow)
		}

		*dst = uint32(decoded)
		return true, true, nil
	case *uint64:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return true, true, err
		}

		d.started = true
		*dst = decoded
		return true, true, nil
	case *uintptr:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return true, true, err
		}

		d.started = true
		if uint64(uintptr(decoded)) != decoded {
			return true, true, d.reader.fail(ErrOverflow)
		}

		*dst = uintptr(decoded)
		return true, true, nil
	case *float32:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded float32
		if decoded, err = d.reader.DecodeFloat32(); err != nil {
			return true, true, err
		}

		d.started = true
		*dst = decoded
		return true, true, nil
	case *float64:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded float64
		if decoded, err = d.reader.DecodeFloat64(); err != nil {
			return true, true, err
		}

		d.started = true
		*dst = decoded
		return true, true, nil
	case *string:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		var decoded string
		if decoded, err = d.reader.DecodeString(); err != nil {
			return true, true, err
		}

		d.started = true
		*dst = decoded
		return true, true, nil
	case *[]byte:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeBytesTarget(dst)
	case *[]string:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeStringSlice(dst, 0)
	case *[]int:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeIntSlice(dst, 0)
	case *[]int64:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeInt64Slice(dst, 0)
	case *[]uint64:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeUint64Slice(dst, 0)
	case *[]float64:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeFloat64Slice(dst, 0)
	case *[]bool:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeBoolSlice(dst, 0)
	case *[]any:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeAnySlice(dst, 0)
	case *map[string]string:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeMapStringString(dst, 0)
	case *map[string]int:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeMapStringInt(dst, 0)
	case *map[string]int64:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeMapStringInt64(dst, 0)
	case *map[string]uint64:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeMapStringUint64(dst, 0)
	case *map[string]float64:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeMapStringFloat64(dst, 0)
	case *map[string]bool:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeMapStringBool(dst, 0)
	case *map[string]any:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeMapStringAny(dst, 0)
	case *map[any]any:
		if dst == nil {
			return false, false, nil
		}

		d.remainingVisits = maximumReflectionVisits - 1
		d.started = false
		return true, true, d.decodeMapAnyAny(dst, 0)
	case *any:
		if dst == nil {
			return false, false, nil
		}

		if *dst != nil {
			return false, true, nil
		}

		d.remainingVisits = maximumReflectionVisits
		d.started = false
		var decoded any
		if decoded, err = d.decodeAny(0); err != nil {
			return true, true, err
		}

		*dst = decoded
		return true, true, nil
	default:
		return false, true, nil
	}
}

func (d *reflectedDecoder) decode(value reflect.Value, depth int) (err error) {
	return d.decodePlanned(value, d.lookupPlan(value.Type()), depth)
}

func (d *reflectedDecoder) decodePlanned(value reflect.Value, plan *reflectionPlan, depth int) (err error) {
	if err = d.visit(depth); err != nil {
		return err
	}

	if !plan.initialized.Load() {
		plan.once.Do(plan.initialize)
	}

	switch plan.decodeKind {
	case planKindUint64:
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return err
		}

		d.started = true
		value.SetUint(decoded)
		return nil
	case planKindInt64:
		var decoded int64
		if decoded, err = d.reader.DecodeInt64(); err != nil {
			return err
		}

		d.started = true
		value.SetInt(decoded)
		return nil
	case planKindString:
		var decoded string
		if decoded, err = d.reader.DecodeString(); err != nil {
			return err
		}

		d.started = true
		value.SetString(decoded)
		return nil
	case planKindBool:
		var decoded bool
		if decoded, err = d.reader.DecodeBool(); err != nil {
			return err
		}

		d.started = true
		value.SetBool(decoded)
		return nil
	case planKindFloat64:
		var decoded float64
		if decoded, err = d.reader.DecodeFloat64(); err != nil {
			return err
		}

		d.started = true
		value.SetFloat(decoded)
		return nil
	case planKindUint:
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return err
		}

		d.started = true
		if value.OverflowUint(decoded) {
			return d.reader.fail(ErrOverflow)
		}

		value.SetUint(decoded)
		return nil
	case planKindInt:
		var decoded int64
		if decoded, err = d.reader.DecodeInt64(); err != nil {
			return err
		}

		d.started = true
		if value.OverflowInt(decoded) {
			return d.reader.fail(ErrOverflow)
		}

		value.SetInt(decoded)
		return nil
	case planKindFloat32:
		return d.decodeFloat32Value(value)
	case planKindStruct:
		return d.decodeStruct(value, plan.fields, plan.fieldsByName, depth)
	case planKindArray:
		return d.decodeFixedArray(value, plan.element, depth)
	case planKindBytes:
		return d.decodeNullableBytes(value)
	case planKindPointer:
		return d.decodePointerFast(plan, value, depth)
	case planKindSliceString:
		if value.CanAddr() {
			return d.decodeStringSlice(value.Addr().Interface().(*[]string), depth)
		}
	case planKindSliceInt:
		if value.CanAddr() {
			return d.decodeIntSlice(value.Addr().Interface().(*[]int), depth)
		}
	case planKindSliceInt64:
		if value.CanAddr() {
			return d.decodeInt64Slice(value.Addr().Interface().(*[]int64), depth)
		}
	case planKindSliceUint64:
		if value.CanAddr() {
			return d.decodeUint64Slice(value.Addr().Interface().(*[]uint64), depth)
		}
	case planKindSliceFloat64:
		if value.CanAddr() {
			return d.decodeFloat64Slice(value.Addr().Interface().(*[]float64), depth)
		}
	case planKindSliceBool:
		if value.CanAddr() {
			return d.decodeBoolSlice(value.Addr().Interface().(*[]bool), depth)
		}
	case planKindSliceAny:
		if value.CanAddr() {
			return d.decodeAnySlice(value.Addr().Interface().(*[]any), depth)
		}
	case planKindMapStringString:
		if value.CanAddr() {
			return d.decodeMapStringString(value.Addr().Interface().(*map[string]string), depth)
		}
	case planKindMapStringInt:
		if value.CanAddr() {
			return d.decodeMapStringInt(value.Addr().Interface().(*map[string]int), depth)
		}
	case planKindMapStringInt64:
		if value.CanAddr() {
			return d.decodeMapStringInt64(value.Addr().Interface().(*map[string]int64), depth)
		}
	case planKindMapStringUint64:
		if value.CanAddr() {
			return d.decodeMapStringUint64(value.Addr().Interface().(*map[string]uint64), depth)
		}
	case planKindMapStringFloat64:
		if value.CanAddr() {
			return d.decodeMapStringFloat64(value.Addr().Interface().(*map[string]float64), depth)
		}
	case planKindMapStringBool:
		if value.CanAddr() {
			return d.decodeMapStringBool(value.Addr().Interface().(*map[string]bool), depth)
		}
	case planKindMapStringAny:
		if value.CanAddr() {
			return d.decodeMapStringAny(value.Addr().Interface().(*map[string]any), depth)
		}
	case planKindMapAnyAny:
		if value.CanAddr() {
			return d.decodeMapAnyAny(value.Addr().Interface().(*map[any]any), depth)
		}
	}

	return d.decodeGeneric(plan, value, depth)
}

func (d *reflectedDecoder) decodeGeneric(plan *reflectionPlan, value reflect.Value, depth int) (err error) {
	if plan.kind == reflect.Pointer && value.IsNil() && value.CanSet() {
		value.Set(reflect.New(value.Type().Elem()))
	}

	if (plan.decodeHook || plan.kind == reflect.Interface) && value.CanInterface() {
		if hook, ok := value.Interface().(Decodee); ok {
			return hook.DecodeMessagePack(d.reader)
		}
	}

	if plan.decodeAddressHook && value.CanAddr() && value.Addr().CanInterface() {
		if hook, ok := value.Addr().Interface().(Decodee); ok {
			return hook.DecodeMessagePack(d.reader)
		}
	}

	var tag byte
	if tag, err = d.reader.peekTag(); err != nil {
		return err
	}

	d.started = true
	if tag == 0xc0 && plan.nullable {
		if err = d.reader.DecodeNil(); err != nil {
			return err
		}

		value.SetZero()
		return nil
	}

	return plan.decode(d, plan, value, tag, depth)
}

func (d *reflectedDecoder) visit(depth int) (err error) {
	if depth == maximumReflectionDepth || d.remainingVisits == 0 {
		return d.reader.fail(ErrLimitExceeded)
	}

	d.remainingVisits--
	return nil
}

func (d *reflectedDecoder) decodePointer(plan *reflectionPlan, value reflect.Value, _ byte, depth int) (err error) {
	return d.decodePlanned(value.Elem(), plan.element, depth+1)
}

func (d *reflectedDecoder) decodePointerFast(plan *reflectionPlan, value reflect.Value, depth int) (err error) {
	var tag byte
	if tag, err = d.reader.peekTag(); err != nil {
		return err
	}

	d.started = true
	if tag == 0xc0 {
		if err = d.reader.DecodeNil(); err != nil {
			return err
		}

		value.SetZero()
		return nil
	}

	if value.IsNil() && value.CanSet() {
		value.Set(reflect.New(value.Type().Elem()))
	}

	return d.decodePlanned(value.Elem(), plan.element, depth+1)
}

func (d *reflectedDecoder) decodeBool(_ *reflectionPlan, value reflect.Value, _ byte, _ int) (err error) {
	var decoded bool
	if decoded, err = d.reader.DecodeBool(); err != nil {
		return err
	}

	value.SetBool(decoded)
	return nil
}

func (d *reflectedDecoder) decodeString(_ *reflectionPlan, value reflect.Value, _ byte, _ int) (err error) {
	var decoded string
	if decoded, err = d.reader.DecodeString(); err != nil {
		return err
	}

	value.SetString(decoded)
	return nil
}

func (d *reflectedDecoder) decodeUnsupported(_ *reflectionPlan, _ reflect.Value, _ byte, _ int) (err error) {
	return d.reader.fail(ErrUnsupportedType)
}

func (d *reflectedDecoder) decodeInt(_ *reflectionPlan, value reflect.Value, _ byte, _ int) (err error) {
	var decoded int64
	if decoded, err = d.reader.DecodeInt64(); err != nil {
		return err
	}

	if value.OverflowInt(decoded) {
		return d.reader.fail(ErrOverflow)
	}

	value.SetInt(decoded)
	return nil
}

func (d *reflectedDecoder) decodeUint(_ *reflectionPlan, value reflect.Value, _ byte, _ int) (err error) {
	var decoded uint64
	if decoded, err = d.reader.DecodeUint64(); err != nil {
		return err
	}

	if value.OverflowUint(decoded) {
		return d.reader.fail(ErrOverflow)
	}

	value.SetUint(decoded)
	return nil
}

func (d *reflectedDecoder) decodeFloat32Value(value reflect.Value) (err error) {
	var narrow float32
	if narrow, err = d.reader.DecodeFloat32(); err != nil {
		return err
	}

	d.started = true
	setFloat32Value(value, narrow)
	return nil
}

func setFloat32Value(value reflect.Value, narrow float32) {
	if value.CanAddr() {
		*value.Addr().Convert(reflect.TypeFor[*float32]()).Interface().(*float32) = narrow
		return
	}

	value.Set(reflect.ValueOf(narrow).Convert(value.Type()))
}

func (d *reflectedDecoder) decodeFloat(_ *reflectionPlan, value reflect.Value, _ byte, _ int) (err error) {
	if value.Kind() == reflect.Float32 {
		return d.decodeFloat32Value(value)
	}

	var decoded float64
	if decoded, err = d.reader.DecodeFloat64(); err != nil {
		return err
	}

	value.SetFloat(decoded)
	return nil
}

func (d *reflectedDecoder) decodeBytes(_ *reflectionPlan, value reflect.Value, _ byte, _ int) (err error) {
	var decoded []byte
	if decoded, err = d.reader.readPayload("decode reflected bytes", false, value.Bytes()); err != nil {
		return err
	}

	value.SetBytes(decoded)
	return nil
}

func (d *reflectedDecoder) decodeNullableBytes(value reflect.Value) (err error) {
	var (
		decoded []byte
		isNil   bool
	)

	if decoded, isNil, err = d.reader.readNullableBytes(value.Bytes()); err != nil {
		return err
	}

	d.started = true
	if isNil {
		value.SetZero()
		return nil
	}

	value.SetBytes(decoded)
	return nil
}

func (d *reflectedDecoder) decodeBytesTarget(dst *[]byte) (err error) {
	var (
		decoded []byte
		isNil   bool
	)

	if decoded, isNil, err = d.reader.readNullableBytes(*dst); err != nil {
		return err
	}

	d.started = true
	if isNil {
		*dst = nil
		return nil
	}

	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeSliceHeader(depth int, leaf bool) (count uint32, isNil bool, err error) {
	var tag byte
	if tag, err = d.reader.peekTag(); err != nil {
		return 0, false, err
	}

	d.started = true
	if tag == 0xc0 {
		if err = d.reader.DecodeNil(); err != nil {
			return 0, false, err
		}

		return 0, true, nil
	}

	if count, err = d.reader.DecodeArrayHeader(); err != nil {
		return 0, false, err
	}

	if uint64(count) > d.remainingVisits {
		return 0, false, d.reader.fail(ErrLimitExceeded)
	}

	if leaf && count > 0 {
		if depth+1 == maximumReflectionDepth {
			return 0, false, d.reader.fail(ErrLimitExceeded)
		}

		d.remainingVisits -= uint64(count)
	}

	return count, false, nil
}

func (d *reflectedDecoder) decodeMapHeader(depth int, leaf bool) (count uint32, isNil bool, err error) {
	var tag byte
	if tag, err = d.reader.peekTag(); err != nil {
		return 0, false, err
	}

	d.started = true
	if tag == 0xc0 {
		if err = d.reader.DecodeNil(); err != nil {
			return 0, false, err
		}

		return 0, true, nil
	}

	if count, err = d.reader.DecodeMapHeader(); err != nil {
		return 0, false, err
	}

	if uint64(count)*2 > d.remainingVisits {
		return 0, false, d.reader.fail(ErrLimitExceeded)
	}

	if leaf && count > 0 {
		if depth+1 == maximumReflectionDepth {
			return 0, false, d.reader.fail(ErrLimitExceeded)
		}

		d.remainingVisits -= uint64(count) * 2
	}

	return count, false, nil
}

func (d *reflectedDecoder) canPreallocateSlice(count uint32) (ok bool) {
	if count <= maxInitialSliceCap {
		return true
	}

	if uint64(count) > uint64(^uint(0)>>1) {
		return false
	}

	var (
		remaining uint64
		known     bool
	)

	if remaining, known = d.reader.knownRemainingBytes(); !known {
		return false
	}

	return uint64(count) <= remaining
}

func (d *reflectedDecoder) decodeStringSlice(dst *[]string, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeSliceHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			*dst = (*dst)[:0]
			return nil
		}

		*dst = make([]string, 0)
		return nil
	}

	var (
		existing = *dst
		oldLen   = len(existing)
		reused   = uint64(cap(existing)) >= uint64(count)
		decoded  []string
	)

	if reused {
		decoded = existing[:int(count)]
	} else if d.canPreallocateSlice(count) {
		decoded = make([]string, int(count))
	}

	if decoded != nil {
		var handled bool
		if handled, err = d.reader.decodeStringSlice(decoded); handled {
			if err != nil {
				return err
			}
		} else {
			for index := range decoded {
				if decoded[index], err = d.reader.DecodeString(); err != nil {
					return err
				}
			}
		}

		if reused && int(count) < oldLen {
			clear(existing[int(count):oldLen])
		}

		*dst = decoded
		return nil
	}

	decoded = make([]string, 0, maxInitialSliceCap)
	for index := uint32(0); index < count; index++ {
		var item string
		if item, err = d.reader.DecodeString(); err != nil {
			return err
		}

		decoded = append(decoded, item)
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeIntSlice(dst *[]int, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeSliceHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			*dst = (*dst)[:0]
			return nil
		}

		*dst = make([]int, 0)
		return nil
	}

	var (
		existing = *dst
		decoded  []int
	)

	if uint64(cap(existing)) >= uint64(count) {
		decoded = existing[:int(count)]
	} else if d.canPreallocateSlice(count) {
		decoded = make([]int, int(count))
	}

	if decoded != nil {
		var handled bool
		if handled, err = d.reader.decodeIntSlice(decoded); handled {
			if err != nil {
				return err
			}
		} else {
			for index := range decoded {
				var item int64
				if item, err = d.reader.DecodeInt64(); err != nil {
					return err
				}

				if int64(int(item)) != item {
					return d.reader.fail(ErrOverflow)
				}

				decoded[index] = int(item)
			}
		}

		*dst = decoded
		return nil
	}

	decoded = make([]int, 0, maxInitialSliceCap)
	for index := uint32(0); index < count; index++ {
		var item int64
		if item, err = d.reader.DecodeInt64(); err != nil {
			return err
		}

		if int64(int(item)) != item {
			return d.reader.fail(ErrOverflow)
		}

		decoded = append(decoded, int(item))
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeInt64Slice(dst *[]int64, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeSliceHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			*dst = (*dst)[:0]
			return nil
		}

		*dst = make([]int64, 0)
		return nil
	}

	var (
		existing = *dst
		decoded  []int64
	)

	if uint64(cap(existing)) >= uint64(count) {
		decoded = existing[:int(count)]
	} else if d.canPreallocateSlice(count) {
		decoded = make([]int64, int(count))
	}

	if decoded != nil {
		var handled bool
		if handled, err = d.reader.decodeInt64Slice(decoded); handled {
			if err != nil {
				return err
			}
		} else {
			for index := range decoded {
				if decoded[index], err = d.reader.DecodeInt64(); err != nil {
					return err
				}
			}
		}

		*dst = decoded
		return nil
	}

	decoded = make([]int64, 0, maxInitialSliceCap)
	for index := uint32(0); index < count; index++ {
		var item int64
		if item, err = d.reader.DecodeInt64(); err != nil {
			return err
		}

		decoded = append(decoded, item)
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeUint64Slice(dst *[]uint64, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeSliceHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			*dst = (*dst)[:0]
			return nil
		}

		*dst = make([]uint64, 0)
		return nil
	}

	var (
		existing = *dst
		decoded  []uint64
	)

	if uint64(cap(existing)) >= uint64(count) {
		decoded = existing[:int(count)]
	} else if d.canPreallocateSlice(count) {
		decoded = make([]uint64, int(count))
	}

	if decoded != nil {
		var handled bool
		if handled, err = d.reader.decodeUint64Slice(decoded); handled {
			if err != nil {
				return err
			}
		} else {
			for index := range decoded {
				if decoded[index], err = d.reader.DecodeUint64(); err != nil {
					return err
				}
			}
		}

		*dst = decoded
		return nil
	}

	decoded = make([]uint64, 0, maxInitialSliceCap)
	for index := uint32(0); index < count; index++ {
		var item uint64
		if item, err = d.reader.DecodeUint64(); err != nil {
			return err
		}

		decoded = append(decoded, item)
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeFloat64Slice(dst *[]float64, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeSliceHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			*dst = (*dst)[:0]
			return nil
		}

		*dst = make([]float64, 0)
		return nil
	}

	var (
		existing = *dst
		decoded  []float64
	)

	if uint64(cap(existing)) >= uint64(count) {
		decoded = existing[:int(count)]
	} else if d.canPreallocateSlice(count) {
		decoded = make([]float64, int(count))
	}

	if decoded != nil {
		var handled bool
		if handled, err = d.reader.decodeFloat64Slice(decoded); handled {
			if err != nil {
				return err
			}
		} else {
			for index := range decoded {
				if decoded[index], err = d.reader.DecodeFloat64(); err != nil {
					return err
				}
			}
		}

		*dst = decoded
		return nil
	}

	decoded = make([]float64, 0, maxInitialSliceCap)
	for index := uint32(0); index < count; index++ {
		var item float64
		if item, err = d.reader.DecodeFloat64(); err != nil {
			return err
		}

		decoded = append(decoded, item)
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeBoolSlice(dst *[]bool, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeSliceHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			*dst = (*dst)[:0]
			return nil
		}

		*dst = make([]bool, 0)
		return nil
	}

	var (
		existing = *dst
		decoded  []bool
	)

	if uint64(cap(existing)) >= uint64(count) {
		decoded = existing[:int(count)]
	} else if d.canPreallocateSlice(count) {
		decoded = make([]bool, int(count))
	}

	if decoded != nil {
		var handled bool
		if handled, err = d.reader.decodeBoolSlice(decoded); handled {
			if err != nil {
				return err
			}
		} else {
			for index := range decoded {
				if decoded[index], err = d.reader.DecodeBool(); err != nil {
					return err
				}
			}
		}

		*dst = decoded
		return nil
	}

	decoded = make([]bool, 0, maxInitialSliceCap)
	for index := uint32(0); index < count; index++ {
		var item bool
		if item, err = d.reader.DecodeBool(); err != nil {
			return err
		}

		decoded = append(decoded, item)
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeAnySlice(dst *[]any, depth int) (err error) {
	var (
		bb *bytes.Buffer
		br *bytes.Reader
		ok bool
	)

	if bb, br, ok = d.reader.batchSource(); ok {
		if bb != nil {
			return d.decodeAnySliceBuffer(dst, depth, bb)
		}

		return d.decodeAnySliceReader(dst, depth, br)
	}

	return d.decodeAnySliceGeneric(dst, depth)
}

func (d *reflectedDecoder) decodeAnySliceGeneric(dst *[]any, depth int) (err error) {
	var tag byte
	if tag, err = d.reader.peekTag(); err != nil {
		return err
	}

	d.started = true
	if tag == 0xc0 {
		if err = d.reader.DecodeNil(); err != nil {
			return err
		}

		*dst = nil
		return nil
	}

	return d.decodeAnySliceBody(dst, depth)
}

func (d *reflectedDecoder) decodeAnySliceBody(dst *[]any, depth int) (err error) {
	var count uint32
	if count, err = d.reader.DecodeArrayHeader(); err != nil {
		return err
	}

	if uint64(count) > d.remainingVisits {
		return d.reader.fail(ErrLimitExceeded)
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			*dst = (*dst)[:0]
			return nil
		}

		*dst = make([]any, 0)
		return nil
	}

	var (
		existing = *dst
		oldLen   = len(existing)
		reused   = uint64(cap(existing)) >= uint64(count)
		decoded  []any
	)

	if reused {
		decoded = existing[:int(count)]
	} else if d.canPreallocateSlice(count) {
		decoded = make([]any, int(count))
	}

	if decoded != nil {
		var (
			bb *bytes.Buffer
			br *bytes.Reader
			ok bool
		)

		if bb, br, ok = d.reader.batchSource(); ok {
			if bb != nil {
				if err = d.decodeAnySliceElementsBuffer(decoded, depth, bb, bb.Bytes(), 0); err != nil {
					return err
				}
			} else {
				var (
					buf [512]byte
					n   int
				)

				n, _ = br.Read(buf[:])
				if err = d.decodeAnySliceElementsReader(decoded, depth, br, &buf, 0, n); err != nil {
					return err
				}
			}
		} else {
			for index := range decoded {
				if decoded[index], err = d.decodeAny(depth + 1); err != nil {
					return err
				}
			}
		}

		if reused && int(count) < oldLen {
			clear(existing[int(count):oldLen])
		}

		*dst = decoded
		return nil
	}

	return d.decodeAnySliceGrowing(dst, count, depth)
}

func (d *reflectedDecoder) decodeAnySliceGrowing(dst *[]any, count uint32, depth int) (err error) {
	var decoded = make([]any, 0, maxInitialSliceCap)
	for index := uint32(0); index < count; index++ {
		var item any
		if item, err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		decoded = append(decoded, item)
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeAnySliceBuffer(dst *[]any, depth int, bb *bytes.Buffer) (err error) {
	var (
		raw   = bb.Bytes()
		count uint32
		step  int
		ok    bool
	)

	if len(raw) == 0 {
		return d.decodeAnySliceGeneric(dst, depth)
	}

	if raw[0] == 0xc0 {
		d.started = true
		_ = bb.Next(1)
		*dst = nil
		return nil
	}

	if count, step, ok = decodeArrayHeaderFast(raw); !ok {
		return d.decodeAnySliceGeneric(dst, depth)
	}

	var pos = step
	d.started = true
	if uint64(count) > d.remainingVisits {
		_ = bb.Next(pos)
		return d.reader.fail(ErrLimitExceeded)
	}

	if count == 0 {
		_ = bb.Next(pos)
		if *dst != nil {
			clear(*dst)
			*dst = (*dst)[:0]
			return nil
		}

		*dst = make([]any, 0)
		return nil
	}

	var (
		existing = *dst
		oldLen   = len(existing)
		reused   = uint64(cap(existing)) >= uint64(count)
		decoded  []any
	)

	if reused {
		decoded = existing[:int(count)]
	} else if canPreallocateSliceForRemaining(count, uint64(len(raw)-pos)) {
		decoded = make([]any, int(count))
	}

	if decoded != nil {
		if err = d.decodeAnySliceElementsBuffer(decoded, depth, bb, raw, pos); err != nil {
			return err
		}

		if reused && int(count) < oldLen {
			clear(existing[int(count):oldLen])
		}

		*dst = decoded
		return nil
	}

	_ = bb.Next(pos)
	return d.decodeAnySliceGrowing(dst, count, depth)
}

func (d *reflectedDecoder) decodeAnySliceReader(dst *[]any, depth int, br *bytes.Reader) (err error) {
	var (
		buf   [512]byte
		n     int
		count uint32
		step  int
		ok    bool
	)

	n, _ = br.Read(buf[:])
	if n == 0 {
		return d.decodeAnySliceGeneric(dst, depth)
	}

	if buf[0] == 0xc0 {
		d.started = true
		rewindReaderBuf(br, 1, n)
		*dst = nil
		return nil
	}

	if count, step, ok = decodeArrayHeaderFast(buf[:n]); !ok {
		rewindReaderBuf(br, 0, n)
		return d.decodeAnySliceGeneric(dst, depth)
	}

	var pos = step
	d.started = true
	if uint64(count) > d.remainingVisits {
		rewindReaderBuf(br, pos, n)
		return d.reader.fail(ErrLimitExceeded)
	}

	if count == 0 {
		rewindReaderBuf(br, pos, n)
		if *dst != nil {
			clear(*dst)
			*dst = (*dst)[:0]
			return nil
		}

		*dst = make([]any, 0)
		return nil
	}

	var (
		existing = *dst
		oldLen   = len(existing)
		reused   = uint64(cap(existing)) >= uint64(count)
		decoded  []any
	)

	if reused {
		decoded = existing[:int(count)]
	} else if canPreallocateSliceForRemaining(count, uint64(n-pos)+uint64(br.Len())) {
		decoded = make([]any, int(count))
	}

	if decoded != nil {
		if err = d.decodeAnySliceElementsReader(decoded, depth, br, &buf, pos, n); err != nil {
			return err
		}

		if reused && int(count) < oldLen {
			clear(existing[int(count):oldLen])
		}

		*dst = decoded
		return nil
	}

	rewindReaderBuf(br, pos, n)
	return d.decodeAnySliceGrowing(dst, count, depth)
}

func (d *reflectedDecoder) decodeAnySliceElementsBuffer(decoded []any, depth int, bb *bytes.Buffer, raw []byte, pos int) (err error) {
	if depth+1 == maximumReflectionDepth {
		_ = bb.Next(pos)
		return d.reader.fail(ErrLimitExceeded)
	}

	if len(decoded) > 1 {
		return d.decodeAnySliceElementsBufferBatched(decoded, depth, bb, raw, pos)
	}

	var (
		maxPayload      = d.reader.state.limits.MaxPayloadBytes
		canFastLeaf     = depth+2 < maximumReflectionDepth
		remainingVisits = d.remainingVisits
	)

	for index := range decoded {
		if pos < len(raw) {
			var tag = raw[pos]
			if tag == 0xc0 {
				if remainingVisits > 0 {
					remainingVisits--
					pos++
					decoded[index] = nil
					continue
				}
			} else if canFastLeaf && remainingVisits >= 2 {
				if tag <= 0x7f {
					remainingVisits -= 2
					pos++
					decoded[index] = uint8AnyValues[tag]
					continue
				}

				if tag >= 0xa0 && tag <= 0xbf {
					var length = int(tag & 0x1f)
					if uint64(length) <= maxPayload && len(raw)-pos-1 >= length {
						remainingVisits -= 2
						var start = pos + 1
						pos = start + length
						if length == 0 {
							decoded[index] = emptyStringAny
						} else {
							decoded[index] = string(raw[start:pos])
						}

						continue
					}
				} else if tag >= 0xe0 {
					remainingVisits -= 2
					pos++
					decoded[index] = negativeFixintAnyValues[tag-0xe0]
					continue
				} else if tag == 0xc2 || tag == 0xc3 {
					remainingVisits -= 2
					pos++
					decoded[index] = boolAnyValues[tag-0xc2]
					continue
				} else if item, step, ok := decodeAnyTaggedLeafFast(tag, raw[pos+1:], maxPayload); ok {
					remainingVisits -= 2
					pos += step
					decoded[index] = item
					continue
				}
			}
		}

		d.remainingVisits = remainingVisits
		_ = bb.Next(pos)
		if decoded[index], err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		remainingVisits = d.remainingVisits
		raw = bb.Bytes()
		pos = 0
	}
	d.remainingVisits = remainingVisits
	_ = bb.Next(pos)
	return nil
}

func (d *reflectedDecoder) decodeAnySliceElementsBufferBatched(decoded []any, depth int, bb *bytes.Buffer, raw []byte, pos int) (err error) {
	var (
		maxPayload      = d.reader.state.limits.MaxPayloadBytes
		canFastLeaf     = depth+2 < maximumReflectionDepth
		remainingVisits = d.remainingVisits
		slabBuf         [stringSlabSize]byte
		indices         [stringSlabBatch]int
		ends            [stringSlabBatch]uint16
		used            int
		pending         int
	)

	for index := range decoded {
		if pos < len(raw) {
			var tag = raw[pos]
			if tag == 0xc0 {
				if remainingVisits > 0 {
					remainingVisits--
					pos++
					decoded[index] = nil
					continue
				}
			} else if canFastLeaf && remainingVisits >= 2 {
				if tag <= 0x7f {
					remainingVisits -= 2
					pos++
					decoded[index] = uint8AnyValues[tag]
					continue
				}

				if tag >= 0xa0 && tag <= 0xbf {
					var length = int(tag & 0x1f)
					if uint64(length) <= maxPayload && len(raw)-pos-1 >= length {
						remainingVisits -= 2
						var start = pos + 1
						pos = start + length
						if length == 0 {
							decoded[index] = emptyStringAny
							continue
						}

						if pending == len(ends) || used+length > len(slabBuf) {
							flushAnySliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
							used = 0
							pending = 0
						}

						copy(slabBuf[used:], raw[start:pos])
						used += length
						indices[pending] = index
						ends[pending] = uint16(used)
						pending++
						continue
					}
				} else if tag == 0xd9 {
					if len(raw)-pos >= 2 {
						var length = int(raw[pos+1])
						if uint64(length) <= maxPayload && len(raw)-pos-2 >= length {
							remainingVisits -= 2
							var start = pos + 2
							pos = start + length
							if length == 0 {
								decoded[index] = emptyStringAny
								continue
							}

							if pending == len(ends) || used+length > len(slabBuf) {
								flushAnySliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
								used = 0
								pending = 0
							}

							copy(slabBuf[used:], raw[start:pos])
							used += length
							indices[pending] = index
							ends[pending] = uint16(used)
							pending++
							continue
						}
					}
				} else if tag == 0xda {
					if len(raw)-pos >= 3 {
						var length = int(binary.BigEndian.Uint16(raw[pos+1 : pos+3]))
						if length <= stringSlabMaxItem && uint64(length) <= maxPayload && len(raw)-pos-3 >= length {
							remainingVisits -= 2
							var start = pos + 3
							pos = start + length
							if length == 0 {
								decoded[index] = emptyStringAny
								continue
							}

							if pending == len(ends) || used+length > len(slabBuf) {
								flushAnySliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
								used = 0
								pending = 0
							}

							copy(slabBuf[used:], raw[start:pos])
							used += length
							indices[pending] = index
							ends[pending] = uint16(used)
							pending++
							continue
						}
					}
				} else if tag >= 0xe0 {
					remainingVisits -= 2
					pos++
					decoded[index] = negativeFixintAnyValues[tag-0xe0]
					continue
				} else if tag == 0xc2 || tag == 0xc3 {
					remainingVisits -= 2
					pos++
					decoded[index] = boolAnyValues[tag-0xc2]
					continue
				} else if item, step, ok := decodeAnyTaggedLeafFast(tag, raw[pos+1:], maxPayload); ok {
					remainingVisits -= 2
					pos += step
					decoded[index] = item
					continue
				}
			}
		}

		d.remainingVisits = remainingVisits
		_ = bb.Next(pos)
		if decoded[index], err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		remainingVisits = d.remainingVisits
		raw = bb.Bytes()
		pos = 0
	}
	if pending > 0 {
		flushAnySliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
	}

	d.remainingVisits = remainingVisits
	_ = bb.Next(pos)
	return nil
}

func (d *reflectedDecoder) decodeAnySliceElementsReader(decoded []any, depth int, br *bytes.Reader, buf *[512]byte, pos int, n int) (err error) {
	if depth+1 == maximumReflectionDepth {
		rewindReaderBuf(br, pos, n)
		return d.reader.fail(ErrLimitExceeded)
	}

	if len(decoded) > 1 {
		return d.decodeAnySliceElementsReaderBatched(decoded, depth, br, buf, pos, n)
	}

	var (
		maxPayload      = d.reader.state.limits.MaxPayloadBytes
		canFastLeaf     = depth+2 < maximumReflectionDepth
		remainingVisits = d.remainingVisits
		hasMore         = br.Len() > 0
	)

	for index := range decoded {
		if hasMore && n-pos < 32 {
			pos, n = refillReaderBuf(br, buf, pos, n)
			hasMore = br.Len() > 0
		}

		if pos < n {
			var tag = buf[pos]
			if tag == 0xc0 {
				if remainingVisits > 0 {
					remainingVisits--
					pos++
					decoded[index] = nil
					continue
				}
			} else if canFastLeaf && remainingVisits >= 2 {
				if tag <= 0x7f {
					remainingVisits -= 2
					pos++
					decoded[index] = uint8AnyValues[tag]
					continue
				}

				if tag >= 0xa0 && tag <= 0xbf {
					var length = int(tag & 0x1f)
					if uint64(length) <= maxPayload && n-pos-1 >= length {
						remainingVisits -= 2
						var start = pos + 1
						pos = start + length
						if length == 0 {
							decoded[index] = emptyStringAny
						} else {
							decoded[index] = string(buf[start:pos])
						}

						continue
					}
				} else if tag >= 0xe0 {
					remainingVisits -= 2
					pos++
					decoded[index] = negativeFixintAnyValues[tag-0xe0]
					continue
				} else if tag == 0xc2 || tag == 0xc3 {
					remainingVisits -= 2
					pos++
					decoded[index] = boolAnyValues[tag-0xc2]
					continue
				} else if item, step, ok := decodeAnyTaggedLeafFast(tag, buf[pos+1:n], maxPayload); ok {
					remainingVisits -= 2
					pos += step
					decoded[index] = item
					continue
				}
			}
		}

		d.remainingVisits = remainingVisits
		rewindReaderBuf(br, pos, n)
		pos = 0
		n = 0
		if decoded[index], err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		remainingVisits = d.remainingVisits
		hasMore = br.Len() > 0
	}
	d.remainingVisits = remainingVisits
	rewindReaderBuf(br, pos, n)
	return nil
}

func (d *reflectedDecoder) decodeAnySliceElementsReaderBatched(decoded []any, depth int, br *bytes.Reader, buf *[512]byte, pos int, n int) (err error) {
	var (
		maxPayload      = d.reader.state.limits.MaxPayloadBytes
		canFastLeaf     = depth+2 < maximumReflectionDepth
		remainingVisits = d.remainingVisits
		hasMore         = br.Len() > 0
		slabBuf         [stringSlabSize]byte
		indices         [stringSlabBatch]int
		ends            [stringSlabBatch]uint16
		used            int
		pending         int
	)

	for index := range decoded {
		if hasMore && n-pos < 32 {
			pos, n = refillReaderBuf(br, buf, pos, n)
			hasMore = br.Len() > 0
		}

		if pos < n {
			var tag = buf[pos]
			if tag == 0xc0 {
				if remainingVisits > 0 {
					remainingVisits--
					pos++
					decoded[index] = nil
					continue
				}
			} else if canFastLeaf && remainingVisits >= 2 {
				if tag <= 0x7f {
					remainingVisits -= 2
					pos++
					decoded[index] = uint8AnyValues[tag]
					continue
				}

				if tag >= 0xa0 && tag <= 0xbf {
					var length = int(tag & 0x1f)
					if uint64(length) <= maxPayload && n-pos-1 >= length {
						remainingVisits -= 2
						var start = pos + 1
						pos = start + length
						if length == 0 {
							decoded[index] = emptyStringAny
							continue
						}

						if pending == len(ends) || used+length > len(slabBuf) {
							flushAnySliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
							used = 0
							pending = 0
						}

						copy(slabBuf[used:], buf[start:pos])
						used += length
						indices[pending] = index
						ends[pending] = uint16(used)
						pending++
						continue
					}
				} else if tag == 0xd9 {
					if n-pos >= 2 {
						var length = int(buf[pos+1])
						if uint64(length) <= maxPayload && uint64(n-pos-2)+uint64(br.Len()) >= uint64(length) {
							remainingVisits -= 2
							pos += 2
							if length == 0 {
								decoded[index] = emptyStringAny
								continue
							}

							if pending == len(ends) || used+length > len(slabBuf) {
								flushAnySliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
								used = 0
								pending = 0
							}

							pos, n, _ = d.reader.readStringBytesFromReaderBuf(br, buf, pos, n, slabBuf[used:used+length])
							hasMore = br.Len() > 0
							used += length
							indices[pending] = index
							ends[pending] = uint16(used)
							pending++
							continue
						}
					}
				} else if tag == 0xda {
					if n-pos >= 3 {
						var length = int(binary.BigEndian.Uint16(buf[pos+1 : pos+3]))
						if length <= stringSlabMaxItem && uint64(length) <= maxPayload && uint64(n-pos-3)+uint64(br.Len()) >= uint64(length) {
							remainingVisits -= 2
							pos += 3
							if length == 0 {
								decoded[index] = emptyStringAny
								continue
							}

							if pending == len(ends) || used+length > len(slabBuf) {
								flushAnySliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
								used = 0
								pending = 0
							}

							pos, n, _ = d.reader.readStringBytesFromReaderBuf(br, buf, pos, n, slabBuf[used:used+length])
							hasMore = br.Len() > 0
							used += length
							indices[pending] = index
							ends[pending] = uint16(used)
							pending++
							continue
						}
					}
				} else if tag >= 0xe0 {
					remainingVisits -= 2
					pos++
					decoded[index] = negativeFixintAnyValues[tag-0xe0]
					continue
				} else if tag == 0xc2 || tag == 0xc3 {
					remainingVisits -= 2
					pos++
					decoded[index] = boolAnyValues[tag-0xc2]
					continue
				} else if item, step, ok := decodeAnyTaggedLeafFast(tag, buf[pos+1:n], maxPayload); ok {
					remainingVisits -= 2
					pos += step
					decoded[index] = item
					continue
				}
			}
		}

		d.remainingVisits = remainingVisits
		rewindReaderBuf(br, pos, n)
		pos = 0
		n = 0
		if decoded[index], err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		remainingVisits = d.remainingVisits
		hasMore = br.Len() > 0
	}
	if pending > 0 {
		flushAnySliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
	}

	d.remainingVisits = remainingVisits
	rewindReaderBuf(br, pos, n)
	return nil
}

func flushAnySliceSlab(dst []any, slabBuf []byte, indices []int, ends []uint16, pending int) {
	var (
		slab  = string(slabBuf)
		start uint16
	)

	for slot := 0; slot < pending; slot++ {
		var end = ends[slot]
		dst[indices[slot]] = slab[start:end]
		start = end
	}
}

func canPreallocateSliceForRemaining(count uint32, remaining uint64) (ok bool) {
	if count <= maxInitialSliceCap {
		return true
	}

	if uint64(count) > uint64(^uint(0)>>1) {
		return false
	}

	return uint64(count) <= remaining
}

func mapPreallocCapForRemaining(count uint32, remaining uint64) (capacity int) {
	if count <= maxInitialMapCap {
		return int(count)
	}

	if uint64(count) <= remaining/2 && uint64(count) <= uint64(^uint(0)>>1) {
		return int(count)
	}

	return maxInitialMapCap
}

func (d *reflectedDecoder) mapPreallocCap(count uint32) (capacity int) {
	if count <= maxInitialMapCap {
		return int(count)
	}

	var (
		remaining uint64
		known     bool
	)

	if remaining, known = d.reader.knownRemainingBytes(); known && uint64(count) <= remaining/2 {
		if uint64(count) <= uint64(^uint(0)>>1) {
			return int(count)
		}
	}

	return maxInitialMapCap
}

func (d *reflectedDecoder) decodeMapStringString(dst *map[string]string, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeMapHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[string]string)
		return nil
	}

	var decoded map[string]string
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[string]string, d.mapPreallocCap(count))
	}

	var handled bool
	if handled, err = d.reader.decodeMapStringString(decoded, count); handled {
		if err != nil {
			return err
		}

		*dst = decoded
		return nil
	}

	for index := uint32(0); index < count; index++ {
		var (
			k string
			v string
		)

		if k, err = d.reader.DecodeString(); err != nil {
			return err
		}

		if v, err = d.reader.DecodeString(); err != nil {
			return err
		}

		decoded[k] = v
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeMapStringInt(dst *map[string]int, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeMapHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[string]int)
		return nil
	}

	var decoded map[string]int
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[string]int, d.mapPreallocCap(count))
	}

	var handled bool
	if handled, err = d.reader.decodeMapStringInt(decoded, count); handled {
		if err != nil {
			return err
		}

		*dst = decoded
		return nil
	}

	for index := uint32(0); index < count; index++ {
		var (
			k string
			v int64
		)

		if k, err = d.reader.DecodeString(); err != nil {
			return err
		}

		if v, err = d.reader.DecodeInt64(); err != nil {
			return err
		}

		if int64(int(v)) != v {
			return d.reader.fail(ErrOverflow)
		}

		decoded[k] = int(v)
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeMapStringInt64(dst *map[string]int64, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeMapHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[string]int64)
		return nil
	}

	var decoded map[string]int64
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[string]int64, d.mapPreallocCap(count))
	}

	var handled bool
	if handled, err = d.reader.decodeMapStringInt64(decoded, count); handled {
		if err != nil {
			return err
		}

		*dst = decoded
		return nil
	}

	for index := uint32(0); index < count; index++ {
		var (
			k string
			v int64
		)

		if k, err = d.reader.DecodeString(); err != nil {
			return err
		}

		if v, err = d.reader.DecodeInt64(); err != nil {
			return err
		}

		decoded[k] = v
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeMapStringUint64(dst *map[string]uint64, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeMapHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[string]uint64)
		return nil
	}

	var decoded map[string]uint64
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[string]uint64, d.mapPreallocCap(count))
	}

	var handled bool
	if handled, err = d.reader.decodeMapStringUint64(decoded, count); handled {
		if err != nil {
			return err
		}

		*dst = decoded
		return nil
	}

	for index := uint32(0); index < count; index++ {
		var (
			k string
			v uint64
		)

		if k, err = d.reader.DecodeString(); err != nil {
			return err
		}

		if v, err = d.reader.DecodeUint64(); err != nil {
			return err
		}

		decoded[k] = v
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeMapStringFloat64(dst *map[string]float64, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeMapHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[string]float64)
		return nil
	}

	var decoded map[string]float64
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[string]float64, d.mapPreallocCap(count))
	}

	var handled bool
	if handled, err = d.reader.decodeMapStringFloat64(decoded, count); handled {
		if err != nil {
			return err
		}

		*dst = decoded
		return nil
	}

	for index := uint32(0); index < count; index++ {
		var (
			k string
			v float64
		)

		if k, err = d.reader.DecodeString(); err != nil {
			return err
		}

		if v, err = d.reader.DecodeFloat64(); err != nil {
			return err
		}

		decoded[k] = v
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeMapStringBool(dst *map[string]bool, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeMapHeader(depth, true); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[string]bool)
		return nil
	}

	var decoded map[string]bool
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[string]bool, d.mapPreallocCap(count))
	}

	var handled bool
	if handled, err = d.reader.decodeMapStringBool(decoded, count); handled {
		if err != nil {
			return err
		}

		*dst = decoded
		return nil
	}

	for index := uint32(0); index < count; index++ {
		var (
			k string
			v bool
		)

		if k, err = d.reader.DecodeString(); err != nil {
			return err
		}

		if v, err = d.reader.DecodeBool(); err != nil {
			return err
		}

		decoded[k] = v
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeMapStringAny(dst *map[string]any, depth int) (err error) {
	var (
		bb *bytes.Buffer
		br *bytes.Reader
		ok bool
	)

	if bb, br, ok = d.reader.batchSource(); ok {
		if bb != nil {
			return d.decodeMapStringAnyBuffer(dst, depth, bb)
		}

		return d.decodeMapStringAnyReader(dst, depth, br)
	}

	return d.decodeMapStringAnyGeneric(dst, depth)
}

func (d *reflectedDecoder) decodeMapStringAnyGeneric(dst *map[string]any, depth int) (err error) {
	var (
		count uint32
		isNil bool
	)

	if count, isNil, err = d.decodeMapHeader(depth, false); err != nil || isNil {
		if err == nil {
			*dst = nil
		}

		return err
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[string]any)
		return nil
	}

	var decoded map[string]any
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[string]any, d.mapPreallocCap(count))
	}

	if count > 1 && depth+1 < maximumReflectionDepth && d.reader.canBatchGeneric() {
		if err = d.decodeMapStringAnyGenericBatched(decoded, count, depth); err != nil {
			return err
		}

		*dst = decoded
		return nil
	}

	for index := uint32(0); index < count; index++ {
		if err = d.visit(depth + 1); err != nil {
			return err
		}

		var (
			k string
			v any
		)

		if k, err = d.reader.DecodeString(); err != nil {
			return err
		}

		if v, err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		decoded[k] = v
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeMapStringAnyGenericBatched(decoded map[string]any, count uint32, depth int) (err error) {
	var (
		s               = d.reader.state
		maxPayload      = s.limits.MaxPayloadBytes
		canFastLeaf     = depth+2 < maximumReflectionDepth
		remainingVisits = d.remainingVisits
		slabBuf         = d.reader.payloadBuffer(stringMapSlabSize)
		keyEnds         [stringMapSlabBatch]uint16
		valEnds         [stringMapSlabBatch]uint16
		values          [stringMapSlabBatch]any
		used            int
		pending         int
		nextTag         byte
		hasTag          bool
	)

	for index := uint32(0); index < count; index++ {
		if remainingVisits == 0 {
			d.remainingVisits = 0
			return d.reader.fail(ErrLimitExceeded)
		}

		remainingVisits--
		if pending == len(keyEnds) {
			flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
			clear(values[:pending])
			used = 0
			pending = 0
		}

		var (
			keyTag        byte
			valTag        byte
			outlierKey    string
			hasOutlierKey bool
			keyStart      int
			keyEnd        int
			keyLen        uint64
		)

		if hasTag {
			keyTag = nextTag
			hasTag = false
		} else {
			if err = d.reader.readStreamBytes("decode string", s.scratch[:1], false); err != nil {
				d.remainingVisits = remainingVisits
				return err
			}

			keyTag = s.scratch[0]
		}

		if keyTag >= 0xa0 && keyTag <= 0xbf {
			keyLen = uint64(keyTag & 0x1f)
			if keyLen > maxPayload {
				d.remainingVisits = remainingVisits
				return d.reader.fail(ErrLimitExceeded)
			}
		} else if keyLen, err = d.reader.readStringHeaderGeneric(keyTag, maxPayload); err != nil {
			d.remainingVisits = remainingVisits
			return err
		}

		if keyLen > stringSlabMaxItem {
			var buf = make([]byte, int(keyLen))
			if err = d.reader.readStreamBytes("decode string", buf, true); err != nil {
				d.remainingVisits = remainingVisits
				return err
			}

			outlierKey = string(buf)
			hasOutlierKey = true
		} else {
			var keySize = int(keyLen)
			if used+keySize+1 > len(slabBuf) {
				flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
				clear(values[:pending])
				used = 0
				pending = 0
			}

			keyStart = used
			if valTag, err = d.reader.readStreamBytesWithNextTag("decode string", slabBuf[used:used+keySize+1], keySize); err != nil {
				d.remainingVisits = remainingVisits
				return err
			}

			used += keySize
			keyEnd = used
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
				clear(values[:pending])
				used = 0
				pending = 0
			}

			d.remainingVisits = remainingVisits
			var v any
			if v, err = d.decodeAny(depth + 1); err != nil {
				return err
			}

			remainingVisits = d.remainingVisits
			decoded[outlierKey] = v
			slabBuf = d.reader.payloadBuffer(stringMapSlabSize)
			continue
		}

		var extra int
		if index+1 < count {
			extra = 1
		}

		if valTag == 0xc0 {
			if remainingVisits > 0 {
				remainingVisits--
				keyEnds[pending] = uint16(keyEnd)
				valEnds[pending] = uint16(used)
				values[pending] = nil
				pending++
				continue
			}
		} else if canFastLeaf && remainingVisits >= 2 {
			var (
				v         any
				leafFast  bool
				strLength int
				isStr     bool
			)

			if valTag <= 0x7f {
				v = uint8AnyValues[valTag]
				leafFast = true
			} else if valTag >= 0xe0 {
				v = negativeFixintAnyValues[valTag-0xe0]
				leafFast = true
			} else if valTag == 0xc2 || valTag == 0xc3 {
				v = boolAnyValues[valTag-0xc2]
				leafFast = true
			} else if valTag >= 0xa0 && valTag <= 0xbf {
				strLength = int(valTag & 0x1f)
				if uint64(strLength) > maxPayload {
					d.remainingVisits = remainingVisits - 1
					return d.reader.fail(ErrLimitExceeded)
				}

				isStr = true
			} else {
				switch valTag {
				case 0xcc:
					if err = d.reader.readStreamBytes("decode uint64", s.scratch[:1+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					v = uint8AnyValues[s.scratch[0]]
					if extra == 1 {
						nextTag = s.scratch[1]
						hasTag = true
					}

					leafFast = true
				case 0xcd:
					if err = d.reader.readStreamBytes("decode uint64", s.scratch[:2+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					var unsigned = uint64(binary.BigEndian.Uint16(s.scratch[:2]))
					if unsigned <= 0xff {
						v = uint8AnyValues[unsigned]
					} else {
						v = unsigned
					}

					if extra == 1 {
						nextTag = s.scratch[2]
						hasTag = true
					}

					leafFast = true
				case 0xce:
					if err = d.reader.readStreamBytes("decode uint64", s.scratch[:4+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					v = uint64(binary.BigEndian.Uint32(s.scratch[:4]))
					if extra == 1 {
						nextTag = s.scratch[4]
						hasTag = true
					}

					leafFast = true
				case 0xcf:
					if err = d.reader.readStreamBytes("decode uint64", s.scratch[:8+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					v = binary.BigEndian.Uint64(s.scratch[:8])
					if extra == 1 {
						nextTag = s.scratch[8]
						hasTag = true
					}

					leafFast = true
				case 0xd0:
					if err = d.reader.readStreamBytes("decode int64", s.scratch[:1+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					v = int64(int8(s.scratch[0]))
					if extra == 1 {
						nextTag = s.scratch[1]
						hasTag = true
					}

					leafFast = true
				case 0xd1:
					if err = d.reader.readStreamBytes("decode int64", s.scratch[:2+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					v = int64(int16(binary.BigEndian.Uint16(s.scratch[:2])))
					if extra == 1 {
						nextTag = s.scratch[2]
						hasTag = true
					}

					leafFast = true
				case 0xd2:
					if err = d.reader.readStreamBytes("decode int64", s.scratch[:4+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					v = int64(int32(binary.BigEndian.Uint32(s.scratch[:4])))
					if extra == 1 {
						nextTag = s.scratch[4]
						hasTag = true
					}

					leafFast = true
				case 0xd3:
					if err = d.reader.readStreamBytes("decode int64", s.scratch[:8+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					v = int64(binary.BigEndian.Uint64(s.scratch[:8]))
					if extra == 1 {
						nextTag = s.scratch[8]
						hasTag = true
					}

					leafFast = true
				case 0xca:
					if err = d.reader.readStreamBytes("decode float32", s.scratch[:4+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					v = math.Float32frombits(binary.BigEndian.Uint32(s.scratch[:4]))
					if extra == 1 {
						nextTag = s.scratch[4]
						hasTag = true
					}

					leafFast = true
				case 0xcb:
					if err = d.reader.readStreamBytes("decode float64", s.scratch[:8+extra], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					v = math.Float64frombits(binary.BigEndian.Uint64(s.scratch[:8]))
					if extra == 1 {
						nextTag = s.scratch[8]
						hasTag = true
					}

					leafFast = true
				case 0xd9:
					if err = d.reader.readStreamBytes("decode string", s.scratch[:1], true); err != nil {
						d.remainingVisits = remainingVisits - 1
						return err
					}

					strLength = int(s.scratch[0])
					if uint64(strLength) > maxPayload {
						d.remainingVisits = remainingVisits - 1
						return d.reader.fail(ErrLimitExceeded)
					}

					isStr = true
				}
			}

			if leafFast {
				remainingVisits -= 2
				keyEnds[pending] = uint16(keyEnd)
				valEnds[pending] = uint16(used)
				values[pending] = v
				pending++
				continue
			}

			if isStr {
				remainingVisits -= 2
				if strLength == 0 {
					keyEnds[pending] = uint16(keyEnd)
					valEnds[pending] = uint16(used)
					values[pending] = emptyStringAny
					pending++
					continue
				}

				if used+strLength+extra > len(slabBuf) {
					flushStringMapAnySlab(decoded, slabBuf[:keyStart], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
					clear(values[:pending])
					var keySize = keyEnd - keyStart
					if keySize > 0 {
						copy(slabBuf[:keySize], slabBuf[keyStart:keyEnd])
					}

					keyStart = 0
					keyEnd = keySize
					used = keySize
					pending = 0
					if used+strLength+extra > len(slabBuf) {
						extra = 0
					}
				}

				if err = d.reader.readStreamBytes("decode string", slabBuf[used:used+strLength+extra], true); err != nil {
					d.remainingVisits = remainingVisits
					return err
				}

				used += strLength
				if extra == 1 {
					nextTag = slabBuf[used]
					hasTag = true
				}

				keyEnds[pending] = uint16(keyEnd)
				valEnds[pending] = uint16(used)
				pending++
				continue
			}
		}

		var k = flushStringMapAnySlabWithKey(decoded, slabBuf[:keyEnd], keyEnds[:pending], valEnds[:pending], values[:pending], pending, keyStart)
		if pending > 0 {
			clear(values[:pending])
		}

		used = 0
		pending = 0
		hasTag = false
		s.tag = valTag
		s.hasTag = true
		d.remainingVisits = remainingVisits
		var v any
		if v, err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		remainingVisits = d.remainingVisits
		decoded[k] = v
		slabBuf = d.reader.payloadBuffer(stringMapSlabSize)
	}
	if pending > 0 {
		flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
	}

	d.remainingVisits = remainingVisits
	return nil
}

func flushStringMapAnySlab(dst map[string]any, slabBuf []byte, keyEnds []uint16, valEnds []uint16, values []any, pending int) {
	if len(slabBuf) == 0 {
		for slot := 0; slot < pending; slot++ {
			dst[""] = values[slot]
		}
		return
	}

	var (
		slab  = string(slabBuf)
		start uint16
	)

	for slot := 0; slot < pending; slot++ {
		var (
			kEnd = keyEnds[slot]
			vEnd = valEnds[slot]
			key  string
		)

		if kEnd > start {
			key = slab[start:kEnd]
		}

		if vEnd > kEnd {
			dst[key] = slab[kEnd:vEnd]
		} else {
			dst[key] = values[slot]
		}

		start = vEnd
	}
}

func flushStringMapAnySlabWithKey(dst map[string]any, slabBuf []byte, keyEnds []uint16, valEnds []uint16, values []any, pending int, keyStart int) (key string) {
	if len(slabBuf) == 0 {
		for slot := 0; slot < pending; slot++ {
			dst[""] = values[slot]
		}
		return ""
	}

	var (
		slab  = string(slabBuf)
		start uint16
	)

	for slot := 0; slot < pending; slot++ {
		var (
			kEnd = keyEnds[slot]
			vEnd = valEnds[slot]
			k    string
		)

		if kEnd > start {
			k = slab[start:kEnd]
		}

		if vEnd > kEnd {
			dst[k] = slab[kEnd:vEnd]
		} else {
			dst[k] = values[slot]
		}

		start = vEnd
	}
	if len(slab) > keyStart {
		key = slab[keyStart:]
	}

	return key
}

func (d *reflectedDecoder) decodeMapStringAnyBuffer(dst *map[string]any, depth int, bb *bytes.Buffer) (err error) {
	var (
		raw        = bb.Bytes()
		pos        int
		count      uint32
		step       int
		ok         bool
		maxPayload = d.reader.state.limits.MaxPayloadBytes
	)

	if len(raw) == 0 {
		return d.decodeMapStringAnyGeneric(dst, depth)
	}

	if raw[0] == 0xc0 {
		d.started = true
		_ = bb.Next(1)
		*dst = nil
		return nil
	}

	if count, step, ok = decodeMapHeaderFast(raw); !ok {
		return d.decodeMapStringAnyGeneric(dst, depth)
	}

	pos = step
	d.started = true
	if uint64(count)*2 > d.remainingVisits {
		_ = bb.Next(pos)
		return d.reader.fail(ErrLimitExceeded)
	}

	if count == 0 {
		_ = bb.Next(pos)
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[string]any)
		return nil
	}

	if depth+1 == maximumReflectionDepth {
		_ = bb.Next(pos)
		return d.reader.fail(ErrLimitExceeded)
	}

	var decoded map[string]any
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[string]any, mapPreallocCapForRemaining(count, uint64(len(raw)-pos)))
	}

	if count == 1 {
		if err = d.decodeMapStringAnyBufferSingle(decoded, depth, bb, raw, pos, maxPayload); err != nil {
			return err
		}

		*dst = decoded
		return nil
	}

	if err = d.decodeMapStringAnyBufferBatched(decoded, count, depth, bb, raw, pos, maxPayload); err != nil {
		return err
	}

	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeMapStringAnyBufferSingle(decoded map[string]any, depth int, bb *bytes.Buffer, raw []byte, pos int, maxPayload uint64) (err error) {
	var (
		canFastLeaf     = depth+2 < maximumReflectionDepth
		remainingVisits = d.remainingVisits
		k               string
		v               any
		step            int
		ok              bool
	)

	if remainingVisits == 0 {
		d.remainingVisits = 0
		_ = bb.Next(pos)
		return d.reader.fail(ErrLimitExceeded)
	}

	remainingVisits--
	if k, step, ok = decodeFixstrFast(raw[pos:], maxPayload); ok {
		pos += step
	} else if k, step, ok = decodeStr8Fast(raw[pos:], maxPayload); ok {
		pos += step
	} else {
		d.remainingVisits = remainingVisits
		_ = bb.Next(pos)
		if k, err = d.reader.DecodeString(); err != nil {
			return err
		}

		raw = bb.Bytes()
		pos = 0
	}

	if pos < len(raw) {
		var tag = raw[pos]
		if tag == 0xc0 {
			if remainingVisits > 0 {
				remainingVisits--
				pos++
				decoded[k] = nil
				d.remainingVisits = remainingVisits
				_ = bb.Next(pos)
				return nil
			}
		} else if canFastLeaf && remainingVisits >= 2 {
			if tag <= 0x7f {
				remainingVisits -= 2
				pos++
				decoded[k] = uint8AnyValues[tag]
				d.remainingVisits = remainingVisits
				_ = bb.Next(pos)
				return nil
			}

			if tag >= 0xa0 && tag <= 0xbf {
				var length = int(tag & 0x1f)
				if uint64(length) <= maxPayload && len(raw)-pos-1 >= length {
					remainingVisits -= 2
					var start = pos + 1
					pos = start + length
					if length == 0 {
						decoded[k] = emptyStringAny
					} else {
						decoded[k] = string(raw[start:pos])
					}

					d.remainingVisits = remainingVisits
					_ = bb.Next(pos)
					return nil
				}
			} else if tag >= 0xe0 {
				remainingVisits -= 2
				pos++
				decoded[k] = negativeFixintAnyValues[tag-0xe0]
				d.remainingVisits = remainingVisits
				_ = bb.Next(pos)
				return nil
			} else if tag == 0xc2 || tag == 0xc3 {
				remainingVisits -= 2
				pos++
				decoded[k] = boolAnyValues[tag-0xc2]
				d.remainingVisits = remainingVisits
				_ = bb.Next(pos)
				return nil
			} else if v, step, ok = decodeAnyTaggedLeafFast(tag, raw[pos+1:], maxPayload); ok {
				remainingVisits -= 2
				pos += step
				decoded[k] = v
				d.remainingVisits = remainingVisits
				_ = bb.Next(pos)
				return nil
			}
		}
	}

	d.remainingVisits = remainingVisits
	_ = bb.Next(pos)
	if v, err = d.decodeAny(depth + 1); err != nil {
		return err
	}

	decoded[k] = v
	return nil
}

func (d *reflectedDecoder) decodeMapStringAnyBufferBatched(decoded map[string]any, count uint32, depth int, bb *bytes.Buffer, raw []byte, pos int, maxPayload uint64) (err error) {
	var (
		canFastLeaf     = depth+2 < maximumReflectionDepth
		remainingVisits = d.remainingVisits
		slabBuf         [stringMapSlabSize]byte
		keyEnds         [stringMapSlabBatch]uint16
		valEnds         [stringMapSlabBatch]uint16
		values          [stringMapSlabBatch]any
		used            int
		pending         int
	)

	for index := uint32(0); index < count; index++ {
		if remainingVisits == 0 {
			d.remainingVisits = 0
			_ = bb.Next(pos)
			return d.reader.fail(ErrLimitExceeded)
		}

		remainingVisits--
		if pending == len(keyEnds) {
			flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
			clear(values[:pending])
			used = 0
			pending = 0
		}

		var (
			keySpan    []byte
			valSpan    []byte
			v          any
			step       int
			ok         bool
			valueFast  bool
			valueIsStr bool
		)

		if keySpan, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else if keySpan, step, ok = decodeStr8BytesFast(raw[pos:], maxPayload); ok {
			pos += step
		} else {
			d.remainingVisits = remainingVisits
			if keySpan, pos, err = d.reader.readStringSpanFromBuffer(bb, raw, pos, maxPayload); err != nil {
				return err
			}
		}

		if pos < len(raw) {
			var tag = raw[pos]
			if tag == 0xc0 {
				if remainingVisits > 0 {
					remainingVisits--
					pos++
					v = nil
					valueFast = true
				}
			} else if canFastLeaf && remainingVisits >= 2 {
				if tag <= 0x7f {
					remainingVisits -= 2
					pos++
					v = uint8AnyValues[tag]
					valueFast = true
				} else if tag >= 0xa0 && tag <= 0xbf {
					var length = int(tag & 0x1f)
					if uint64(length) <= maxPayload && len(raw)-pos-1 >= length {
						remainingVisits -= 2
						var start = pos + 1
						pos = start + length
						valSpan = raw[start:pos]
						valueIsStr = true
						valueFast = true
					}
				} else if tag == 0xd9 {
					if len(raw)-pos >= 2 {
						var length = int(raw[pos+1])
						if uint64(length) <= maxPayload && len(raw)-pos-2 >= length {
							remainingVisits -= 2
							var start = pos + 2
							pos = start + length
							valSpan = raw[start:pos]
							valueIsStr = true
							valueFast = true
						}
					}
				} else if tag == 0xda {
					if len(raw)-pos >= 3 {
						var length = int(binary.BigEndian.Uint16(raw[pos+1 : pos+3]))
						if length <= stringSlabMaxItem && uint64(length) <= maxPayload && len(raw)-pos-3 >= length {
							remainingVisits -= 2
							var start = pos + 3
							pos = start + length
							valSpan = raw[start:pos]
							valueIsStr = true
							valueFast = true
						}
					}
				} else if tag >= 0xe0 {
					remainingVisits -= 2
					pos++
					v = negativeFixintAnyValues[tag-0xe0]
					valueFast = true
				} else if tag == 0xc2 || tag == 0xc3 {
					remainingVisits -= 2
					pos++
					v = boolAnyValues[tag-0xc2]
					valueFast = true
				} else if v, step, ok = decodeAnyTaggedLeafFast(tag, raw[pos+1:], maxPayload); ok {
					remainingVisits -= 2
					pos += step
					valueFast = true
				}
			}
		}

		if valueFast {
			var keySize = len(keySpan)
			if keySize > stringSlabMaxItem {
				if pending > 0 {
					flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
					clear(values[:pending])
					used = 0
					pending = 0
				}

				if valueIsStr {
					if len(valSpan) == 0 {
						decoded[string(keySpan)] = emptyStringAny
					} else {
						decoded[string(keySpan)] = string(valSpan)
					}
				} else {
					decoded[string(keySpan)] = v
				}

				continue
			}

			var valSize int
			if valueIsStr {
				if len(valSpan) == 0 {
					v = emptyStringAny
					valueIsStr = false
				} else {
					valSize = len(valSpan)
				}
			}

			if used+keySize+valSize > len(slabBuf) {
				flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
				clear(values[:pending])
				used = 0
				pending = 0
			}

			if keySize > 0 {
				copy(slabBuf[used:], keySpan)
				used += keySize
			}

			keyEnds[pending] = uint16(used)
			if valueIsStr {
				copy(slabBuf[used:], valSpan)
				used += valSize
				valEnds[pending] = uint16(used)
			} else {
				valEnds[pending] = uint16(used)
				values[pending] = v
			}

			pending++
			continue
		}

		var k string
		if pending > 0 {
			var keySize = len(keySpan)
			if keySize <= stringSlabMaxItem && used+keySize <= len(slabBuf) {
				var keyStart = used
				if keySize > 0 {
					copy(slabBuf[used:], keySpan)
					used += keySize
				}

				k = flushStringMapAnySlabWithKey(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending, keyStart)
				clear(values[:pending])
				used = 0
				pending = 0
			} else {
				flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
				clear(values[:pending])
				used = 0
				pending = 0
				if keySize > 0 {
					k = string(keySpan)
				}
			}
		} else if len(keySpan) > 0 {
			k = string(keySpan)
		}

		d.remainingVisits = remainingVisits
		_ = bb.Next(pos)
		if v, err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		remainingVisits = d.remainingVisits
		decoded[k] = v
		raw = bb.Bytes()
		pos = 0
	}
	if pending > 0 {
		flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
	}

	d.remainingVisits = remainingVisits
	_ = bb.Next(pos)
	return nil
}

func (d *reflectedDecoder) decodeMapStringAnyReader(dst *map[string]any, depth int, br *bytes.Reader) (err error) {
	var (
		buf        [512]byte
		pos        int
		n          int
		count      uint32
		step       int
		ok         bool
		maxPayload = d.reader.state.limits.MaxPayloadBytes
	)

	n, _ = br.Read(buf[:])
	if n == 0 {
		return d.decodeMapStringAnyGeneric(dst, depth)
	}

	if buf[0] == 0xc0 {
		d.started = true
		rewindReaderBuf(br, 1, n)
		*dst = nil
		return nil
	}

	if count, step, ok = decodeMapHeaderFast(buf[:n]); !ok {
		rewindReaderBuf(br, 0, n)
		return d.decodeMapStringAnyGeneric(dst, depth)
	}

	pos = step
	d.started = true
	if uint64(count)*2 > d.remainingVisits {
		rewindReaderBuf(br, pos, n)
		return d.reader.fail(ErrLimitExceeded)
	}

	if count == 0 {
		rewindReaderBuf(br, pos, n)
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[string]any)
		return nil
	}

	if depth+1 == maximumReflectionDepth {
		rewindReaderBuf(br, pos, n)
		return d.reader.fail(ErrLimitExceeded)
	}

	var decoded map[string]any
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[string]any, mapPreallocCapForRemaining(count, uint64(n-pos)+uint64(br.Len())))
	}

	if count == 1 {
		if err = d.decodeMapStringAnyReaderSingle(decoded, depth, br, &buf, pos, n, maxPayload); err != nil {
			return err
		}

		*dst = decoded
		return nil
	}

	if err = d.decodeMapStringAnyReaderBatched(decoded, count, depth, br, &buf, pos, n, maxPayload); err != nil {
		return err
	}

	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeMapStringAnyReaderSingle(decoded map[string]any, depth int, br *bytes.Reader, buf *[512]byte, pos int, n int, maxPayload uint64) (err error) {
	var (
		canFastLeaf     = depth+2 < maximumReflectionDepth
		remainingVisits = d.remainingVisits
		hasMore         = br.Len() > 0
		k               string
		v               any
		step            int
		ok              bool
	)

	if remainingVisits == 0 {
		d.remainingVisits = 0
		rewindReaderBuf(br, pos, n)
		return d.reader.fail(ErrLimitExceeded)
	}

	remainingVisits--
	if hasMore && n-pos < 32 {
		pos, n = refillReaderBuf(br, buf, pos, n)
		hasMore = br.Len() > 0
	}

	if k, step, ok = decodeFixstrFast(buf[pos:n], maxPayload); ok {
		pos += step
	} else if k, step, ok = decodeStr8Fast(buf[pos:n], maxPayload); ok {
		pos += step
	} else {
		d.remainingVisits = remainingVisits
		rewindReaderBuf(br, pos, n)
		pos = 0
		n = 0
		if k, err = d.reader.DecodeString(); err != nil {
			return err
		}

		hasMore = br.Len() > 0
	}

	if hasMore && n-pos < 32 {
		pos, n = refillReaderBuf(br, buf, pos, n)
		hasMore = br.Len() > 0
	}

	if pos < n {
		var tag = buf[pos]
		if tag == 0xc0 {
			if remainingVisits > 0 {
				remainingVisits--
				pos++
				decoded[k] = nil
				d.remainingVisits = remainingVisits
				rewindReaderBuf(br, pos, n)
				return nil
			}
		} else if canFastLeaf && remainingVisits >= 2 {
			if tag <= 0x7f {
				remainingVisits -= 2
				pos++
				decoded[k] = uint8AnyValues[tag]
				d.remainingVisits = remainingVisits
				rewindReaderBuf(br, pos, n)
				return nil
			}

			if tag >= 0xa0 && tag <= 0xbf {
				var length = int(tag & 0x1f)
				if uint64(length) <= maxPayload && n-pos-1 >= length {
					remainingVisits -= 2
					var start = pos + 1
					pos = start + length
					if length == 0 {
						decoded[k] = emptyStringAny
					} else {
						decoded[k] = string(buf[start:pos])
					}

					d.remainingVisits = remainingVisits
					rewindReaderBuf(br, pos, n)
					return nil
				}
			} else if tag >= 0xe0 {
				remainingVisits -= 2
				pos++
				decoded[k] = negativeFixintAnyValues[tag-0xe0]
				d.remainingVisits = remainingVisits
				rewindReaderBuf(br, pos, n)
				return nil
			} else if tag == 0xc2 || tag == 0xc3 {
				remainingVisits -= 2
				pos++
				decoded[k] = boolAnyValues[tag-0xc2]
				d.remainingVisits = remainingVisits
				rewindReaderBuf(br, pos, n)
				return nil
			} else if v, step, ok = decodeAnyTaggedLeafFast(tag, buf[pos+1:n], maxPayload); ok {
				remainingVisits -= 2
				pos += step
				decoded[k] = v
				d.remainingVisits = remainingVisits
				rewindReaderBuf(br, pos, n)
				return nil
			}
		}
	}

	d.remainingVisits = remainingVisits
	rewindReaderBuf(br, pos, n)
	if v, err = d.decodeAny(depth + 1); err != nil {
		return err
	}

	decoded[k] = v
	return nil
}

func (d *reflectedDecoder) decodeMapStringAnyReaderBatched(decoded map[string]any, count uint32, depth int, br *bytes.Reader, buf *[512]byte, pos int, n int, maxPayload uint64) (err error) {
	var (
		canFastLeaf     = depth+2 < maximumReflectionDepth
		remainingVisits = d.remainingVisits
		hasMore         = br.Len() > 0
		slabBuf         [stringMapSlabSize]byte
		keyEnds         [stringMapSlabBatch]uint16
		valEnds         [stringMapSlabBatch]uint16
		values          [stringMapSlabBatch]any
		used            int
		pending         int
	)

	for index := uint32(0); index < count; index++ {
		if remainingVisits == 0 {
			d.remainingVisits = 0
			rewindReaderBuf(br, pos, n)
			return d.reader.fail(ErrLimitExceeded)
		}

		remainingVisits--
		if pending == len(keyEnds) {
			flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
			clear(values[:pending])
			used = 0
			pending = 0
		}

		if hasMore && n-pos < 48 {
			pos, n = refillReaderBuf(br, buf, pos, n)
			hasMore = br.Len() > 0
		}

		var (
			keySpan       []byte
			outlierKey    string
			hasOutlierKey bool
			keyStart      int
			keyEnd        int
			v             any
			step          int
			ok            bool
		)

		if keySpan, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var keySize = len(keySpan)
			if used+keySize > len(slabBuf) {
				flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
				clear(values[:pending])
				used = 0
				pending = 0
			}

			keyStart = used
			if keySize > 0 {
				copy(slabBuf[used:], keySpan)
				used += keySize
			}

			keyEnd = used
		} else {
			d.remainingVisits = remainingVisits
			var keyLen uint64
			if keyLen, pos, n, err = d.reader.readStringHeaderFromReaderBuf(br, buf, pos, n, maxPayload); err != nil {
				return err
			}

			hasMore = br.Len() > 0
			if keyLen > stringSlabMaxItem {
				if outlierKey, pos, n, err = d.reader.readStringBodyAllocFromReaderBuf(br, buf, pos, n, keyLen); err != nil {
					return err
				}

				hasMore = br.Len() > 0
				hasOutlierKey = true
			} else {
				var keySize = int(keyLen)
				if used+keySize > len(slabBuf) {
					flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
					clear(values[:pending])
					used = 0
					pending = 0
				}

				keyStart = used
				if keySize > 0 {
					if pos, n, err = d.reader.readStringBytesFromReaderBuf(br, buf, pos, n, slabBuf[used:used+keySize]); err != nil {
						return err
					}

					hasMore = br.Len() > 0
					used += keySize
				}

				keyEnd = used
			}
		}

		if hasMore && n-pos < 32 {
			pos, n = refillReaderBuf(br, buf, pos, n)
			hasMore = br.Len() > 0
		}

		if hasOutlierKey {
			if pending > 0 {
				flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
				clear(values[:pending])
				used = 0
				pending = 0
			}

			d.remainingVisits = remainingVisits
			rewindReaderBuf(br, pos, n)
			pos = 0
			n = 0
			if v, err = d.decodeAny(depth + 1); err != nil {
				return err
			}

			remainingVisits = d.remainingVisits
			hasMore = br.Len() > 0
			decoded[outlierKey] = v
			continue
		}

		if pos < n {
			var tag = buf[pos]
			if tag == 0xc0 {
				if remainingVisits > 0 {
					remainingVisits--
					pos++
					keyEnds[pending] = uint16(keyEnd)
					valEnds[pending] = uint16(used)
					values[pending] = nil
					pending++
					continue
				}
			} else if canFastLeaf && remainingVisits >= 2 {
				if tag <= 0x7f {
					remainingVisits -= 2
					pos++
					keyEnds[pending] = uint16(keyEnd)
					valEnds[pending] = uint16(used)
					values[pending] = uint8AnyValues[tag]
					pending++
					continue
				}

				if tag >= 0xa0 && tag <= 0xbf {
					var length = int(tag & 0x1f)
					if uint64(length) <= maxPayload && n-pos-1 >= length {
						remainingVisits -= 2
						var start = pos + 1
						pos = start + length
						if length == 0 {
							keyEnds[pending] = uint16(keyEnd)
							valEnds[pending] = uint16(used)
							values[pending] = emptyStringAny
							pending++
							continue
						}

						if used+length > len(slabBuf) {
							flushStringMapAnySlab(decoded, slabBuf[:keyStart], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
							clear(values[:pending])
							var keySize = keyEnd - keyStart
							if keySize > 0 {
								copy(slabBuf[:keySize], slabBuf[keyStart:keyEnd])
							}

							keyStart = 0
							keyEnd = keySize
							used = keySize
							pending = 0
						}

						copy(slabBuf[used:], buf[start:pos])
						used += length
						keyEnds[pending] = uint16(keyEnd)
						valEnds[pending] = uint16(used)
						pending++
						continue
					}
				} else if tag == 0xd9 {
					if n-pos >= 2 {
						var length = int(buf[pos+1])
						if uint64(length) <= maxPayload && uint64(n-pos-2)+uint64(br.Len()) >= uint64(length) {
							remainingVisits -= 2
							pos += 2
							if length == 0 {
								keyEnds[pending] = uint16(keyEnd)
								valEnds[pending] = uint16(used)
								values[pending] = emptyStringAny
								pending++
								continue
							}

							if used+length > len(slabBuf) {
								flushStringMapAnySlab(decoded, slabBuf[:keyStart], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
								clear(values[:pending])
								var keySize = keyEnd - keyStart
								if keySize > 0 {
									copy(slabBuf[:keySize], slabBuf[keyStart:keyEnd])
								}

								keyStart = 0
								keyEnd = keySize
								used = keySize
								pending = 0
							}

							pos, n, _ = d.reader.readStringBytesFromReaderBuf(br, buf, pos, n, slabBuf[used:used+length])
							hasMore = br.Len() > 0
							used += length
							keyEnds[pending] = uint16(keyEnd)
							valEnds[pending] = uint16(used)
							pending++
							continue
						}
					}
				} else if tag == 0xda {
					if n-pos >= 3 {
						var length = int(binary.BigEndian.Uint16(buf[pos+1 : pos+3]))
						if length <= stringSlabMaxItem && uint64(length) <= maxPayload && uint64(n-pos-3)+uint64(br.Len()) >= uint64(length) {
							remainingVisits -= 2
							pos += 3
							if length == 0 {
								keyEnds[pending] = uint16(keyEnd)
								valEnds[pending] = uint16(used)
								values[pending] = emptyStringAny
								pending++
								continue
							}

							if used+length > len(slabBuf) {
								flushStringMapAnySlab(decoded, slabBuf[:keyStart], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
								clear(values[:pending])
								var keySize = keyEnd - keyStart
								if keySize > 0 {
									copy(slabBuf[:keySize], slabBuf[keyStart:keyEnd])
								}

								keyStart = 0
								keyEnd = keySize
								used = keySize
								pending = 0
							}

							pos, n, _ = d.reader.readStringBytesFromReaderBuf(br, buf, pos, n, slabBuf[used:used+length])
							hasMore = br.Len() > 0
							used += length
							keyEnds[pending] = uint16(keyEnd)
							valEnds[pending] = uint16(used)
							pending++
							continue
						}
					}
				} else if tag >= 0xe0 {
					remainingVisits -= 2
					pos++
					keyEnds[pending] = uint16(keyEnd)
					valEnds[pending] = uint16(used)
					values[pending] = negativeFixintAnyValues[tag-0xe0]
					pending++
					continue
				} else if tag == 0xc2 || tag == 0xc3 {
					remainingVisits -= 2
					pos++
					keyEnds[pending] = uint16(keyEnd)
					valEnds[pending] = uint16(used)
					values[pending] = boolAnyValues[tag-0xc2]
					pending++
					continue
				} else if v, step, ok = decodeAnyTaggedLeafFast(tag, buf[pos+1:n], maxPayload); ok {
					remainingVisits -= 2
					pos += step
					keyEnds[pending] = uint16(keyEnd)
					valEnds[pending] = uint16(used)
					values[pending] = v
					pending++
					continue
				}
			}
		}

		var k = flushStringMapAnySlabWithKey(decoded, slabBuf[:keyEnd], keyEnds[:pending], valEnds[:pending], values[:pending], pending, keyStart)
		if pending > 0 {
			clear(values[:pending])
		}

		used = 0
		pending = 0
		d.remainingVisits = remainingVisits
		rewindReaderBuf(br, pos, n)
		pos = 0
		n = 0
		if v, err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		remainingVisits = d.remainingVisits
		hasMore = br.Len() > 0
		decoded[k] = v
	}
	if pending > 0 {
		flushStringMapAnySlab(decoded, slabBuf[:used], keyEnds[:pending], valEnds[:pending], values[:pending], pending)
	}

	d.remainingVisits = remainingVisits
	rewindReaderBuf(br, pos, n)
	return nil
}

func decodeStr8Fast(raw []byte, maxPayload uint64) (value string, step int, ok bool) {
	if len(raw) < 2 || raw[0] != 0xd9 {
		return "", 0, false
	}

	var length = int(raw[1])
	if uint64(length) > maxPayload || len(raw)-2 < length {
		return "", 0, false
	}

	return string(raw[2 : 2+length]), 2 + length, true
}

func decodeAnyTaggedLeafFast(tag byte, tail []byte, maxPayload uint64) (value any, step int, ok bool) {
	switch tag {
	case 0xcc:
		if len(tail) >= 1 {
			return uint8AnyValues[tail[0]], 2, true
		}
	case 0xcd:
		if len(tail) >= 2 {
			var decoded = uint64(binary.BigEndian.Uint16(tail[:2]))
			if decoded <= 0xff {
				return uint8AnyValues[decoded], 3, true
			}

			return decoded, 3, true
		}
	case 0xce:
		if len(tail) >= 4 {
			return uint64(binary.BigEndian.Uint32(tail[:4])), 5, true
		}
	case 0xcf:
		if len(tail) >= 8 {
			return binary.BigEndian.Uint64(tail[:8]), 9, true
		}
	case 0xd0:
		if len(tail) >= 1 {
			return int64(int8(tail[0])), 2, true
		}
	case 0xd1:
		if len(tail) >= 2 {
			return int64(int16(binary.BigEndian.Uint16(tail[:2]))), 3, true
		}
	case 0xd2:
		if len(tail) >= 4 {
			return int64(int32(binary.BigEndian.Uint32(tail[:4]))), 5, true
		}
	case 0xd3:
		if len(tail) >= 8 {
			return int64(binary.BigEndian.Uint64(tail[:8])), 9, true
		}
	case 0xca:
		if len(tail) >= 4 {
			return math.Float32frombits(binary.BigEndian.Uint32(tail[:4])), 5, true
		}
	case 0xcb:
		if len(tail) >= 8 {
			return math.Float64frombits(binary.BigEndian.Uint64(tail[:8])), 9, true
		}
	case 0xd9:
		if len(tail) >= 1 {
			var length = int(tail[0])
			if uint64(length) <= maxPayload && len(tail)-1 >= length {
				if length == 0 {
					return emptyStringAny, 2, true
				}

				return string(tail[1 : 1+length]), 2 + length, true
			}
		}
	case 0xc4:
		if len(tail) >= 1 {
			var length = int(tail[0])
			if uint64(length) <= maxPayload && len(tail)-1 >= length {
				if length == 0 {
					return make([]byte, 0), 2, true
				}

				var decoded = make([]byte, length)
				copy(decoded, tail[1:1+length])
				return decoded, 2 + length, true
			}
		}
	}
	return nil, 0, false
}

var (
	uint8AnyValues = [256]any{
		uint64(0), uint64(1), uint64(2), uint64(3), uint64(4), uint64(5), uint64(6), uint64(7),
		uint64(8), uint64(9), uint64(10), uint64(11), uint64(12), uint64(13), uint64(14), uint64(15),
		uint64(16), uint64(17), uint64(18), uint64(19), uint64(20), uint64(21), uint64(22), uint64(23),
		uint64(24), uint64(25), uint64(26), uint64(27), uint64(28), uint64(29), uint64(30), uint64(31),
		uint64(32), uint64(33), uint64(34), uint64(35), uint64(36), uint64(37), uint64(38), uint64(39),
		uint64(40), uint64(41), uint64(42), uint64(43), uint64(44), uint64(45), uint64(46), uint64(47),
		uint64(48), uint64(49), uint64(50), uint64(51), uint64(52), uint64(53), uint64(54), uint64(55),
		uint64(56), uint64(57), uint64(58), uint64(59), uint64(60), uint64(61), uint64(62), uint64(63),
		uint64(64), uint64(65), uint64(66), uint64(67), uint64(68), uint64(69), uint64(70), uint64(71),
		uint64(72), uint64(73), uint64(74), uint64(75), uint64(76), uint64(77), uint64(78), uint64(79),
		uint64(80), uint64(81), uint64(82), uint64(83), uint64(84), uint64(85), uint64(86), uint64(87),
		uint64(88), uint64(89), uint64(90), uint64(91), uint64(92), uint64(93), uint64(94), uint64(95),
		uint64(96), uint64(97), uint64(98), uint64(99), uint64(100), uint64(101), uint64(102), uint64(103),
		uint64(104), uint64(105), uint64(106), uint64(107), uint64(108), uint64(109), uint64(110), uint64(111),
		uint64(112), uint64(113), uint64(114), uint64(115), uint64(116), uint64(117), uint64(118), uint64(119),
		uint64(120), uint64(121), uint64(122), uint64(123), uint64(124), uint64(125), uint64(126), uint64(127),
		uint64(128), uint64(129), uint64(130), uint64(131), uint64(132), uint64(133), uint64(134), uint64(135),
		uint64(136), uint64(137), uint64(138), uint64(139), uint64(140), uint64(141), uint64(142), uint64(143),
		uint64(144), uint64(145), uint64(146), uint64(147), uint64(148), uint64(149), uint64(150), uint64(151),
		uint64(152), uint64(153), uint64(154), uint64(155), uint64(156), uint64(157), uint64(158), uint64(159),
		uint64(160), uint64(161), uint64(162), uint64(163), uint64(164), uint64(165), uint64(166), uint64(167),
		uint64(168), uint64(169), uint64(170), uint64(171), uint64(172), uint64(173), uint64(174), uint64(175),
		uint64(176), uint64(177), uint64(178), uint64(179), uint64(180), uint64(181), uint64(182), uint64(183),
		uint64(184), uint64(185), uint64(186), uint64(187), uint64(188), uint64(189), uint64(190), uint64(191),
		uint64(192), uint64(193), uint64(194), uint64(195), uint64(196), uint64(197), uint64(198), uint64(199),
		uint64(200), uint64(201), uint64(202), uint64(203), uint64(204), uint64(205), uint64(206), uint64(207),
		uint64(208), uint64(209), uint64(210), uint64(211), uint64(212), uint64(213), uint64(214), uint64(215),
		uint64(216), uint64(217), uint64(218), uint64(219), uint64(220), uint64(221), uint64(222), uint64(223),
		uint64(224), uint64(225), uint64(226), uint64(227), uint64(228), uint64(229), uint64(230), uint64(231),
		uint64(232), uint64(233), uint64(234), uint64(235), uint64(236), uint64(237), uint64(238), uint64(239),
		uint64(240), uint64(241), uint64(242), uint64(243), uint64(244), uint64(245), uint64(246), uint64(247),
		uint64(248), uint64(249), uint64(250), uint64(251), uint64(252), uint64(253), uint64(254), uint64(255),
	}
	negativeFixintAnyValues = [32]any{
		int64(-32), int64(-31), int64(-30), int64(-29), int64(-28), int64(-27), int64(-26), int64(-25),
		int64(-24), int64(-23), int64(-22), int64(-21), int64(-20), int64(-19), int64(-18), int64(-17),
		int64(-16), int64(-15), int64(-14), int64(-13), int64(-12), int64(-11), int64(-10), int64(-9),
		int64(-8), int64(-7), int64(-6), int64(-5), int64(-4), int64(-3), int64(-2), int64(-1),
	}
	boolAnyValues  = [2]any{false, true}
	emptyStringAny = any("")
)

func (d *reflectedDecoder) decodeMapAnyAny(dst *map[any]any, depth int) (err error) {
	var tag byte
	if tag, err = d.reader.peekTag(); err != nil {
		return err
	}

	d.started = true
	if tag == 0xc0 {
		if err = d.reader.DecodeNil(); err != nil {
			return err
		}

		*dst = nil
		return nil
	}

	return d.decodeMapAnyAnyBody(dst, depth)
}

func (d *reflectedDecoder) decodeMapAnyAnyBody(dst *map[any]any, depth int) (err error) {
	var count uint32
	if count, err = d.reader.DecodeMapHeader(); err != nil {
		return err
	}

	if uint64(count)*2 > d.remainingVisits {
		return d.reader.fail(ErrLimitExceeded)
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			return nil
		}

		*dst = make(map[any]any)
		return nil
	}

	var decoded map[any]any
	if *dst != nil {
		clear(*dst)
		decoded = *dst
	} else {
		decoded = make(map[any]any, d.mapPreallocCap(count))
	}

	for index := uint32(0); index < count; index++ {
		var (
			k any
			v any
		)

		if k, err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		switch k.(type) {
		case []byte, []any, map[any]any:
			return d.reader.fail(ErrTypeMismatch)
		}

		if v, err = d.decodeAny(depth + 1); err != nil {
			return err
		}

		decoded[k] = v
	}
	*dst = decoded
	return nil
}

func (d *reflectedDecoder) decodeFixedArray(value reflect.Value, element *reflectionPlan, depth int) (err error) {
	var count uint32
	if count, err = d.reader.DecodeArrayHeader(); err != nil {
		return err
	}

	d.started = true
	if uint64(count) > d.remainingVisits {
		return d.reader.fail(ErrLimitExceeded)
	}

	if uint64(count) != uint64(value.Len()) {
		return d.reader.fail(ErrTypeMismatch)
	}

	if count == 0 {
		return nil
	}

	if !element.initialized.Load() {
		element.once.Do(element.initialize)
	}

	if element.decodeKind >= planKindBool && element.decodeKind <= planKindString {
		if depth+1 == maximumReflectionDepth {
			return d.reader.fail(ErrLimitExceeded)
		}

		d.remainingVisits -= uint64(count)
		switch element.decodeKind {
		case planKindInt64:
			for index := 0; index < value.Len(); index++ {
				var decoded int64
				if decoded, err = d.reader.DecodeInt64(); err != nil {
					return err
				}

				value.Index(index).SetInt(decoded)
			}
			return nil
		case planKindUint64:
			for index := 0; index < value.Len(); index++ {
				var decoded uint64
				if decoded, err = d.reader.DecodeUint64(); err != nil {
					return err
				}

				value.Index(index).SetUint(decoded)
			}
			return nil
		case planKindString:
			for index := 0; index < value.Len(); index++ {
				var decoded string
				if decoded, err = d.reader.DecodeString(); err != nil {
					return err
				}

				value.Index(index).SetString(decoded)
			}
			return nil
		case planKindBool:
			for index := 0; index < value.Len(); index++ {
				var decoded bool
				if decoded, err = d.reader.DecodeBool(); err != nil {
					return err
				}

				value.Index(index).SetBool(decoded)
			}
			return nil
		case planKindFloat64:
			for index := 0; index < value.Len(); index++ {
				var decoded float64
				if decoded, err = d.reader.DecodeFloat64(); err != nil {
					return err
				}

				value.Index(index).SetFloat(decoded)
			}
			return nil
		case planKindInt:
			for index := 0; index < value.Len(); index++ {
				var decoded int64
				if decoded, err = d.reader.DecodeInt64(); err != nil {
					return err
				}

				var target = value.Index(index)
				if target.OverflowInt(decoded) {
					return d.reader.fail(ErrOverflow)
				}

				target.SetInt(decoded)
			}
			return nil
		case planKindUint:
			for index := 0; index < value.Len(); index++ {
				var decoded uint64
				if decoded, err = d.reader.DecodeUint64(); err != nil {
					return err
				}

				var target = value.Index(index)
				if target.OverflowUint(decoded) {
					return d.reader.fail(ErrOverflow)
				}

				target.SetUint(decoded)
			}
			return nil
		case planKindFloat32:
			for index := 0; index < value.Len(); index++ {
				if err = d.decodeFloat32Value(value.Index(index)); err != nil {
					return err
				}
			}
			return nil
		}
	}

	for index := 0; index < value.Len(); index++ {
		if err = d.decodePlanned(value.Index(index), element, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (d *reflectedDecoder) decodeArray(plan *reflectionPlan, value reflect.Value, _ byte, depth int) (err error) {
	if value.Kind() == reflect.Array {
		return d.decodeFixedArray(value, plan.element, depth)
	}

	var count uint32
	if count, err = d.reader.DecodeArrayHeader(); err != nil {
		return err
	}

	if uint64(count) > d.remainingVisits {
		return d.reader.fail(ErrLimitExceeded)
	}

	var sliceType = value.Type()
	if count == 0 {
		value.Set(reflect.MakeSlice(sliceType, 0, 0))
		return nil
	}

	// Cap initial storage so an untrusted header count cannot allocate unbounded memory.
	var (
		initial = cappedSliceCap(count, sliceType.Elem().Size())
		decoded = reflect.MakeSlice(sliceType, initial, initial)
		element = plan.element
	)

	for index := uint32(0); index < count; index++ {
		if int(index) == decoded.Len() {
			var nextLen = decoded.Len() * 2
			if uint64(nextLen) > uint64(count) {
				nextLen = int(count)
			}

			var grown = reflect.MakeSlice(sliceType, nextLen, nextLen)
			reflect.Copy(grown, decoded)
			decoded = grown
		}

		if err = d.decodePlanned(decoded.Index(int(index)), element, depth+1); err != nil {
			return err
		}
	}
	value.Set(decoded)
	return nil
}

func (d *reflectedDecoder) decodeMap(plan *reflectionPlan, value reflect.Value, _ byte, depth int) (err error) {
	var count uint32
	if count, err = d.reader.DecodeMapHeader(); err != nil {
		return err
	}

	if uint64(count)*2 > d.remainingVisits {
		return d.reader.fail(ErrLimitExceeded)
	}

	var (
		mapType = value.Type()
		decoded = reflect.MakeMapWithSize(mapType, cappedMapCap(count))
	)

	if count == 0 {
		value.Set(decoded)
		return nil
	}

	var (
		decodedKey   = reflect.New(mapType.Key()).Elem()
		decodedValue = reflect.New(mapType.Elem()).Elem()
		keyPlan      = plan.key
		elementPlan  = plan.element
	)

	for index := uint32(0); index < count; index++ {
		if index > 0 {
			decodedKey.SetZero()
			decodedValue.SetZero()
		}

		if err = d.decodePlanned(decodedKey, keyPlan, depth+1); err != nil {
			return err
		}

		if !decodedKey.Comparable() {
			return d.reader.fail(ErrTypeMismatch)
		}

		if err = d.decodePlanned(decodedValue, elementPlan, depth+1); err != nil {
			return err
		}

		decoded.SetMapIndex(decodedKey, decodedValue)
	}
	value.Set(decoded)
	return nil
}

func (d *reflectedDecoder) decodeStructPlan(plan *reflectionPlan, value reflect.Value, _ byte, depth int) (err error) {
	return d.decodeStruct(value, plan.fields, plan.fieldsByName, depth)
}

func (d *reflectedDecoder) decodeStruct(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int) (err error) {
	var s = d.reader.state
	if s != nil && s.err == nil && !s.eof && !s.hasTag && s.reader != nil {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok {
				return d.decodeStructReader(value, fields, fieldsByName, depth, br)
			}
		} else if s.kind == readerKindBytesBuffer {
			if bb, ok := s.reader.(*bytes.Buffer); ok {
				return d.decodeStructBuffer(value, fields, fieldsByName, depth, bb)
			}
		} else {
			_, _, err = d.decodeStructGeneric(value, fields, fieldsByName, depth, false, 0, false)
			return err
		}
	}

	return d.decodeStructSlow(value, fields, fieldsByName, depth)
}

func (d *reflectedDecoder) decodeStructSlow(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int) (err error) {
	var count uint32
	if count, err = d.reader.DecodeMapHeader(); err != nil {
		return err
	}

	d.started = true
	if uint64(count)*2 > d.remainingVisits {
		return d.reader.fail(ErrLimitExceeded)
	}

	if count > 0 && depth+1 == maximumReflectionDepth {
		return d.reader.fail(ErrLimitExceeded)
	}

	for index := uint32(0); index < count; index++ {
		if d.remainingVisits == 0 {
			return d.reader.fail(ErrLimitExceeded)
		}

		d.remainingVisits--
		var name []byte
		if name, err = d.reader.readStringPayload(); err != nil {
			return err
		}

		var field *reflectionField
		if int(index) < len(fields) && string(name) == fields[index].name {
			field = &fields[index]
		} else if fieldIndex, ok := fieldsByName[string(name)]; ok {
			field = &fields[fieldIndex]
		}

		if field == nil {
			if d.remainingVisits == 0 {
				return d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			if err = d.reader.Skip(); err != nil {
				return err
			}

			continue
		}

		if field.decodeKind != planKindGeneric {
			if d.remainingVisits == 0 {
				return d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			switch field.decodeKind {
			case planKindUint64:
				var decoded uint64
				if decoded, err = d.reader.DecodeUint64(); err != nil {
					return err
				}

				value.Field(field.index).SetUint(decoded)
				continue
			case planKindInt64:
				var decoded int64
				if decoded, err = d.reader.DecodeInt64(); err != nil {
					return err
				}

				value.Field(field.index).SetInt(decoded)
				continue
			case planKindString:
				var decoded string
				if decoded, err = d.reader.DecodeString(); err != nil {
					return err
				}

				value.Field(field.index).SetString(decoded)
				continue
			case planKindBool:
				var decoded bool
				if decoded, err = d.reader.DecodeBool(); err != nil {
					return err
				}

				value.Field(field.index).SetBool(decoded)
				continue
			case planKindFloat64:
				var decoded float64
				if decoded, err = d.reader.DecodeFloat64(); err != nil {
					return err
				}

				value.Field(field.index).SetFloat(decoded)
				continue
			case planKindUint:
				var decoded uint64
				if decoded, err = d.reader.DecodeUint64(); err != nil {
					return err
				}

				var target = value.Field(field.index)
				if target.OverflowUint(decoded) {
					return d.reader.fail(ErrOverflow)
				}

				target.SetUint(decoded)
				continue
			case planKindInt:
				var decoded int64
				if decoded, err = d.reader.DecodeInt64(); err != nil {
					return err
				}

				var target = value.Field(field.index)
				if target.OverflowInt(decoded) {
					return d.reader.fail(ErrOverflow)
				}

				target.SetInt(decoded)
				continue
			case planKindFloat32:
				if err = d.decodeFloat32Value(value.Field(field.index)); err != nil {
					return err
				}

				continue
			}
		}

		var childPlan = field.plan
		if !childPlan.initialized.Load() {
			childPlan.once.Do(childPlan.initialize)
		}

		if childPlan.decodeKind == planKindStruct {
			if err = d.visit(depth + 1); err != nil {
				return err
			}

			if err = d.decodeStruct(value.Field(field.index), childPlan.fields, childPlan.fieldsByName, depth+1); err != nil {
				return err
			}

			continue
		}

		if childPlan.decodeKind == planKindBytes {
			if err = d.visit(depth + 1); err != nil {
				return err
			}

			if err = d.decodeNullableBytes(value.Field(field.index)); err != nil {
				return err
			}

			continue
		}

		if childPlan.decodeKind == planKindArray {
			if err = d.visit(depth + 1); err != nil {
				return err
			}

			if err = d.decodeFixedArray(value.Field(field.index), childPlan.element, depth+1); err != nil {
				return err
			}

			continue
		}

		if err = d.decodePlanned(value.Field(field.index), childPlan, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (d *reflectedDecoder) decodeStructGeneric(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int, hasTag bool, nextTag byte, trailingNext bool) (outTag byte, outHasTag bool, err error) {
	var (
		s          = d.reader.state
		src        = s.reader
		maxPayload = s.limits.MaxPayloadBytes
		count      uint32
		tag        byte
	)

	if hasTag {
		tag = nextTag
		hasTag = false
	} else {
		if err = d.reader.readStreamBytes("decode map header", s.scratch[:1], false); err != nil {
			return 0, false, err
		}

		tag = s.scratch[0]
	}

	if tag >= 0x80 && tag <= 0x8f {
		count = uint32(tag & 0x0f)
	} else if tag == 0xde {
		if err = d.reader.readStreamBytes("decode map header", s.scratch[:2], true); err != nil {
			return 0, false, err
		}

		count = uint32(binary.BigEndian.Uint16(s.scratch[:2]))
	} else if tag == 0xdf {
		if err = d.reader.readStreamBytes("decode map header", s.scratch[:4], true); err != nil {
			return 0, false, err
		}

		count = binary.BigEndian.Uint32(s.scratch[:4])
	} else {
		return 0, false, d.reader.fail(readTypeError(tag))
	}

	d.started = true
	if uint64(count)*2 > d.remainingVisits {
		return 0, false, d.reader.fail(ErrLimitExceeded)
	}

	if count > 0 && depth+1 == maximumReflectionDepth {
		return 0, false, d.reader.fail(ErrLimitExceeded)
	}

	for index := uint32(0); index < count; index++ {
		if d.remainingVisits == 0 {
			return 0, false, d.reader.fail(ErrLimitExceeded)
		}

		d.remainingVisits--
		var (
			keyTag    byte
			name      []byte
			valTag    byte
			hasValTag bool
			hasMore   = index+1 < count || trailingNext
			extra     int
		)

		if hasMore {
			extra = 1
		}

		if hasTag {
			keyTag = nextTag
			hasTag = false
		} else {
			if err = d.reader.readStreamBytes("decode string", s.scratch[:1], true); err != nil {
				return 0, false, err
			}

			keyTag = s.scratch[0]
		}

		if keyTag >= 0xa0 && keyTag <= 0xbf {
			var keyLen = int(keyTag & 0x1f)
			if uint64(keyLen) > maxPayload {
				return 0, false, d.reader.fail(ErrLimitExceeded)
			}

			var keyBuf []byte
			if keyLen+1 <= len(s.scratch) {
				keyBuf = s.scratch[:keyLen+1]
			} else {
				keyBuf = d.reader.payloadBuffer(keyLen + 1)
			}

			if err = d.reader.readStreamBytes("decode string", keyBuf, true); err != nil {
				return 0, false, err
			}

			name = keyBuf[:keyLen]
			valTag = keyBuf[keyLen]
			hasValTag = true
		} else {
			s.tag = keyTag
			s.hasTag = true
			if name, err = d.reader.readStringPayload(); err != nil {
				return 0, false, err
			}
		}

		var field *reflectionField
		if int(index) < len(fields) && string(name) == fields[index].name {
			field = &fields[index]
		} else if fieldIndex, found := fieldsByName[string(name)]; found {
			field = &fields[fieldIndex]
		}

		if field == nil {
			if d.remainingVisits == 0 {
				return 0, false, d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			if hasValTag {
				s.tag = valTag
				s.hasTag = true
			}

			if err = d.reader.Skip(); err != nil {
				return 0, false, err
			}

			hasTag = false
			continue
		}

		if field.decodeKind != planKindGeneric {
			if d.remainingVisits == 0 {
				return 0, false, d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			if !hasValTag {
				if err = d.reader.readStreamBytes("decode field", s.scratch[:1], true); err != nil {
					return 0, false, err
				}

				valTag = s.scratch[0]
			}

			switch field.decodeKind {
			case planKindUint64:
				if valTag <= 0x7f {
					value.Field(field.index).SetUint(uint64(valTag))
					continue
				}

				if valTag >= 0xe0 {
					return 0, false, d.reader.fail(ErrOverflow)
				}

				var decoded uint64
				if decoded, nextTag, hasTag, err = d.reader.readCoalescedUint64(valTag, extra); err != nil {
					return 0, false, err
				}

				value.Field(field.index).SetUint(decoded)
				continue
			case planKindInt64:
				if valTag <= 0x7f {
					value.Field(field.index).SetInt(int64(valTag))
					continue
				}

				if valTag >= 0xe0 {
					value.Field(field.index).SetInt(int64(int8(valTag)))
					continue
				}

				var decoded int64
				if decoded, nextTag, hasTag, err = d.reader.readCoalescedInt64(valTag, extra); err != nil {
					return 0, false, err
				}

				value.Field(field.index).SetInt(decoded)
				continue
			case planKindUint:
				var decoded uint64
				if valTag <= 0x7f {
					decoded = uint64(valTag)
				} else if valTag >= 0xe0 {
					return 0, false, d.reader.fail(ErrOverflow)
				} else if decoded, nextTag, hasTag, err = d.reader.readCoalescedUint64(valTag, 0); err != nil {
					return 0, false, err
				}

				var target = value.Field(field.index)
				if target.OverflowUint(decoded) {
					return 0, false, d.reader.fail(ErrOverflow)
				}

				target.SetUint(decoded)
				continue
			case planKindInt:
				var decoded int64
				if valTag <= 0x7f {
					decoded = int64(valTag)
				} else if valTag >= 0xe0 {
					decoded = int64(int8(valTag))
				} else if decoded, nextTag, hasTag, err = d.reader.readCoalescedInt64(valTag, 0); err != nil {
					return 0, false, err
				}

				var target = value.Field(field.index)
				if target.OverflowInt(decoded) {
					return 0, false, d.reader.fail(ErrOverflow)
				}

				target.SetInt(decoded)
				continue
			case planKindBool:
				if valTag == 0xc2 || valTag == 0xc3 {
					value.Field(field.index).SetBool(valTag == 0xc3)
					continue
				}

				return 0, false, d.reader.fail(readTypeError(valTag))
			case planKindFloat64:
				if valTag == 0xcb {
					if err = d.reader.readStreamBytes("decode float64", s.scratch[:8+extra], true); err != nil {
						return 0, false, err
					}

					value.Field(field.index).SetFloat(math.Float64frombits(binary.BigEndian.Uint64(s.scratch[:8])))
					if extra == 1 {
						nextTag = s.scratch[8]
						hasTag = true
					}

					continue
				}

				if valTag == 0xca {
					if err = d.reader.readStreamBytes("decode float64", s.scratch[:4+extra], true); err != nil {
						return 0, false, err
					}

					value.Field(field.index).SetFloat(float64(math.Float32frombits(binary.BigEndian.Uint32(s.scratch[:4]))))
					if extra == 1 {
						nextTag = s.scratch[4]
						hasTag = true
					}

					continue
				}

				return 0, false, d.reader.fail(readTypeError(valTag))
			case planKindFloat32:
				if valTag != 0xca {
					return 0, false, d.reader.fail(readTypeError(valTag))
				}

				if err = d.reader.readStreamBytes("decode float32", s.scratch[:4+extra], true); err != nil {
					return 0, false, err
				}

				setFloat32Value(value.Field(field.index), math.Float32frombits(binary.BigEndian.Uint32(s.scratch[:4])))
				if extra == 1 {
					nextTag = s.scratch[4]
					hasTag = true
				}

				continue
			case planKindString:
				var length int
				if valTag >= 0xa0 && valTag <= 0xbf {
					length = int(valTag & 0x1f)
				} else if valTag == 0xd9 {
					if err = d.reader.readStreamBytes("decode string", s.scratch[:1], true); err != nil {
						return 0, false, err
					}

					length = int(s.scratch[0])
				} else {
					s.tag = valTag
					s.hasTag = true
					var decoded string
					if decoded, err = d.reader.DecodeString(); err != nil {
						return 0, false, err
					}

					value.Field(field.index).SetString(decoded)
					continue
				}

				if uint64(length) > maxPayload {
					return 0, false, d.reader.fail(ErrLimitExceeded)
				}

				if length == 0 {
					value.Field(field.index).SetString("")
					continue
				}

				var valBuf []byte
				if length+extra <= len(s.scratch) {
					valBuf = s.scratch[:length+extra]
				} else {
					valBuf = d.reader.payloadBuffer(length + extra)
				}

				if err = d.reader.readStreamBytes("decode string", valBuf, true); err != nil {
					return 0, false, err
				}

				value.Field(field.index).SetString(string(valBuf[:length]))
				if extra == 1 {
					nextTag = valBuf[length]
					hasTag = true
				}

				continue
			}
		}

		var childPlan = field.plan
		if !childPlan.initialized.Load() {
			childPlan.once.Do(childPlan.initialize)
		}

		if childPlan.decodeKind == planKindStruct {
			if err = d.visit(depth + 1); err != nil {
				return 0, false, err
			}

			if nextTag, hasTag, err = d.decodeStructGeneric(value.Field(field.index), childPlan.fields, childPlan.fieldsByName, depth+1, hasValTag, valTag, hasMore); err != nil {
				return 0, false, err
			}

			s = d.reader.state
			if s.err != nil {
				return 0, false, s.err
			}

			if s.kind != readerKindGeneric || s.reader != src || s.hasTag || s.eof {
				return 0, false, d.decodeStructRemaining(value, fields, fieldsByName, depth, index+1, count)
			}

			maxPayload = s.limits.MaxPayloadBytes
			continue
		}

		if childPlan.decodeKind == planKindSliceString {
			var target = value.Field(field.index)
			if target.CanAddr() {
				if err = d.visit(depth + 1); err != nil {
					return 0, false, err
				}

				if nextTag, hasTag, err = d.decodeStringSliceGenericField(target.Addr().Interface().(*[]string), depth+1, hasValTag, valTag, hasMore); err != nil {
					return 0, false, err
				}

				continue
			}
		}

		if hasValTag {
			s.tag = valTag
			s.hasTag = true
		}

		if err = d.decodePlanned(value.Field(field.index), childPlan, depth+1); err != nil {
			return 0, false, err
		}

		s = d.reader.state
		if s.err != nil {
			return 0, false, s.err
		}

		if s.kind != readerKindGeneric || s.reader != src || s.hasTag || s.eof {
			return 0, false, d.decodeStructRemaining(value, fields, fieldsByName, depth, index+1, count)
		}

		maxPayload = s.limits.MaxPayloadBytes
		hasTag = false
	}
	return nextTag, hasTag, nil
}

func (d *reflectedDecoder) decodeStringSliceGenericField(dst *[]string, depth int, hasTag bool, tag byte, trailingNext bool) (outTag byte, outHasTag bool, err error) {
	var s = d.reader.state
	if !hasTag {
		if err = d.reader.readStreamBytes("decode array header", s.scratch[:1], true); err != nil {
			return 0, false, err
		}

		tag = s.scratch[0]
	}

	if tag == 0xc0 {
		*dst = nil
		return 0, false, nil
	}

	if tag < 0x90 || tag > 0x9f {
		s.tag = tag
		s.hasTag = true
		if err = d.decodeStringSlice(dst, depth); err != nil {
			return 0, false, err
		}

		return 0, false, nil
	}

	var count = uint32(tag & 0x0f)
	if uint64(count) > d.remainingVisits {
		return 0, false, d.reader.fail(ErrLimitExceeded)
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			*dst = (*dst)[:0]
			return 0, false, nil
		}

		*dst = make([]string, 0)
		return 0, false, nil
	}

	if depth+1 == maximumReflectionDepth {
		return 0, false, d.reader.fail(ErrLimitExceeded)
	}

	d.remainingVisits -= uint64(count)
	var (
		existing = *dst
		oldLen   = len(existing)
		reused   = cap(existing) >= int(count)
		decoded  []string
	)

	if reused {
		decoded = existing[:int(count)]
	} else {
		decoded = make([]string, int(count))
	}

	if outTag, outHasTag, err = d.reader.decodeStringSliceGeneric(decoded, false, 0, trailingNext); err != nil {
		return 0, false, err
	}

	if reused && int(count) < oldLen {
		clear(existing[int(count):oldLen])
	}

	*dst = decoded
	return outTag, outHasTag, nil
}

func (d *reflectedDecoder) decodeStructRemaining(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int, start uint32, count uint32) (err error) {
	for index := start; index < count; index++ {
		if d.remainingVisits == 0 {
			return d.reader.fail(ErrLimitExceeded)
		}

		d.remainingVisits--
		var name []byte
		if name, err = d.reader.readStringPayload(); err != nil {
			return err
		}

		var field *reflectionField
		if int(index) < len(fields) && string(name) == fields[index].name {
			field = &fields[index]
		} else if fieldIndex, ok := fieldsByName[string(name)]; ok {
			field = &fields[fieldIndex]
		}

		if field == nil {
			if d.remainingVisits == 0 {
				return d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			if err = d.reader.Skip(); err != nil {
				return err
			}

			continue
		}

		if field.decodeKind != planKindGeneric {
			if d.remainingVisits == 0 {
				return d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			if err = d.decodeScalarFieldSlow(value.Field(field.index), field.decodeKind); err != nil {
				return err
			}

			continue
		}

		if err = d.decodePlanned(value.Field(field.index), field.plan, depth+1); err != nil {
			return err
		}
	}
	return nil
}

func (d *reflectedDecoder) decodeScalarFieldSlow(target reflect.Value, kind uint8) (err error) {
	switch kind {
	case planKindUint64:
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return err
		}

		target.SetUint(decoded)
		return nil
	case planKindInt64:
		var decoded int64
		if decoded, err = d.reader.DecodeInt64(); err != nil {
			return err
		}

		target.SetInt(decoded)
		return nil
	case planKindString:
		var decoded string
		if decoded, err = d.reader.DecodeString(); err != nil {
			return err
		}

		target.SetString(decoded)
		return nil
	case planKindBool:
		var decoded bool
		if decoded, err = d.reader.DecodeBool(); err != nil {
			return err
		}

		target.SetBool(decoded)
		return nil
	case planKindFloat64:
		var decoded float64
		if decoded, err = d.reader.DecodeFloat64(); err != nil {
			return err
		}

		target.SetFloat(decoded)
		return nil
	case planKindUint:
		var decoded uint64
		if decoded, err = d.reader.DecodeUint64(); err != nil {
			return err
		}

		if target.OverflowUint(decoded) {
			return d.reader.fail(ErrOverflow)
		}

		target.SetUint(decoded)
		return nil
	case planKindInt:
		var decoded int64
		if decoded, err = d.reader.DecodeInt64(); err != nil {
			return err
		}

		if target.OverflowInt(decoded) {
			return d.reader.fail(ErrOverflow)
		}

		target.SetInt(decoded)
		return nil
	case planKindFloat32:
		return d.decodeFloat32Value(target)
	}
	return nil
}

func (d *reflectedDecoder) decodeStructBuffer(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int, bb *bytes.Buffer) (err error) {
	var (
		raw []byte
		pos int
	)

	if raw, pos, err = d.decodeStructBufferCursor(value, fields, fieldsByName, depth, bb, bb.Bytes(), 0); err != nil {
		return err
	}

	if pos > 0 && pos <= len(raw) {
		_ = bb.Next(pos)
	}

	return nil
}

func (d *reflectedDecoder) decodeStructBufferCursor(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int, bb *bytes.Buffer, raw []byte, pos int) (nextRaw []byte, nextPos int, err error) {
	var (
		count        uint32
		step         int
		ok           bool
		maxPayload   = d.reader.state.limits.MaxPayloadBytes
		checkPrefix8 = maxPayload >= 7
	)

	if count, step, ok = decodeMapHeaderFast(raw[pos:]); ok {
		pos += step
	} else {
		_ = bb.Next(pos)
		if count, err = d.reader.DecodeMapHeader(); err != nil {
			return nil, 0, err
		}

		raw = bb.Bytes()
		pos = 0
	}

	d.started = true
	if uint64(count)*2 > d.remainingVisits {
		_ = bb.Next(pos)
		return nil, 0, d.reader.fail(ErrLimitExceeded)
	}

	if count > 0 && depth+1 == maximumReflectionDepth {
		_ = bb.Next(pos)
		return nil, 0, d.reader.fail(ErrLimitExceeded)
	}

	for index := uint32(0); index < count; index++ {
		if d.remainingVisits == 0 {
			_ = bb.Next(pos)
			return nil, 0, d.reader.fail(ErrLimitExceeded)
		}

		d.remainingVisits--
		var field *reflectionField
		if checkPrefix8 && int(index) < len(fields) {
			var candidate = &fields[index]
			if candidate.keyMask != 0 && len(raw)-pos >= 8 && (binary.LittleEndian.Uint64(raw[pos:])&candidate.keyMask) == candidate.keyPrefix8 {
				field = candidate
				pos += int(candidate.keyLen)
			}
		}

		if field == nil {
			var name []byte
			if name, step, ok = decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
				pos += step
			} else {
				_ = bb.Next(pos)
				if name, err = d.reader.readStringPayload(); err != nil {
					return nil, 0, err
				}

				raw = bb.Bytes()
				pos = 0
			}

			if int(index) < len(fields) && string(name) == fields[index].name {
				field = &fields[index]
			} else if fieldIndex, found := fieldsByName[string(name)]; found {
				field = &fields[fieldIndex]
			}
		}

		if field == nil {
			if d.remainingVisits == 0 {
				_ = bb.Next(pos)
				return nil, 0, d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			_ = bb.Next(pos)
			if err = d.reader.Skip(); err != nil {
				return nil, 0, err
			}

			raw = bb.Bytes()
			pos = 0
			continue
		}

		if field.decodeKind != planKindGeneric {
			if d.remainingVisits == 0 {
				_ = bb.Next(pos)
				return nil, 0, d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			var rem = raw[pos:]
			switch field.decodeKind {
			case planKindUint64:
				if len(rem) > 0 {
					var tag = rem[0]
					if tag <= 0x7f {
						value.Field(field.index).SetUint(uint64(tag))
						pos++
						continue
					}

					var decoded uint64
					if decoded, step, ok = decodeTaggedUint64Fast(tag, rem[1:]); ok {
						value.Field(field.index).SetUint(decoded)
						pos += step
						continue
					}
				}
			case planKindInt64:
				if len(rem) > 0 {
					var tag = rem[0]
					if tag <= 0x7f {
						value.Field(field.index).SetInt(int64(tag))
						pos++
						continue
					}

					if tag >= 0xe0 {
						value.Field(field.index).SetInt(int64(int8(tag)))
						pos++
						continue
					}

					if tag >= 0xd0 && tag <= 0xd3 {
						var decoded int64
						if decoded, step, ok = decodeTaggedSignedInt64Fast(tag, rem[1:]); ok {
							value.Field(field.index).SetInt(decoded)
							pos += step
							continue
						}
					} else if tag >= 0xcc && tag <= 0xce {
						var unsigned uint64
						if unsigned, step, ok = decodeTaggedUint64Fast(tag, rem[1:]); ok {
							value.Field(field.index).SetInt(int64(unsigned))
							pos += step
							continue
						}
					}
				}
			case planKindString:
				var decoded string
				if decoded, step, ok = decodeFixstrFast(rem, maxPayload); ok {
					value.Field(field.index).SetString(decoded)
					pos += step
					continue
				}

				if len(rem) >= 2 && rem[0] == 0xd9 {
					var length = int(rem[1])
					if uint64(length) <= maxPayload && len(rem)-2 >= length {
						value.Field(field.index).SetString(string(rem[2 : 2+length]))
						pos += 2 + length
						continue
					}
				}
			case planKindBool:
				if len(rem) > 0 && (rem[0] == 0xc2 || rem[0] == 0xc3) {
					value.Field(field.index).SetBool(rem[0] == 0xc3)
					pos++
					continue
				}
			case planKindFloat64:
				if len(rem) >= 9 && rem[0] == 0xcb {
					value.Field(field.index).SetFloat(math.Float64frombits(binary.BigEndian.Uint64(rem[1:9])))
					pos += 9
					continue
				}

				if len(rem) >= 5 && rem[0] == 0xca {
					value.Field(field.index).SetFloat(float64(math.Float32frombits(binary.BigEndian.Uint32(rem[1:5]))))
					pos += 5
					continue
				}
			case planKindUint:
				if len(rem) > 0 {
					var (
						tag     = rem[0]
						decoded uint64
					)

					if tag <= 0x7f {
						decoded = uint64(tag)
						step = 1
						ok = true
					} else {
						decoded, step, ok = decodeTaggedUint64Fast(tag, rem[1:])
					}

					if ok {
						pos += step
						var target = value.Field(field.index)
						if target.OverflowUint(decoded) {
							_ = bb.Next(pos)
							return nil, 0, d.reader.fail(ErrOverflow)
						}

						target.SetUint(decoded)
						continue
					}
				}
			case planKindInt:
				if len(rem) > 0 {
					var (
						tag     = rem[0]
						decoded int64
					)

					if tag <= 0x7f {
						decoded = int64(tag)
						step = 1
						ok = true
					} else if tag >= 0xe0 {
						decoded = int64(int8(tag))
						step = 1
						ok = true
					} else if tag >= 0xd0 && tag <= 0xd3 {
						decoded, step, ok = decodeTaggedSignedInt64Fast(tag, rem[1:])
					} else if tag >= 0xcc && tag <= 0xce {
						var unsigned uint64
						if unsigned, step, ok = decodeTaggedUint64Fast(tag, rem[1:]); ok {
							decoded = int64(unsigned)
						}
					} else {
						ok = false
					}

					if ok {
						pos += step
						var target = value.Field(field.index)
						if target.OverflowInt(decoded) {
							_ = bb.Next(pos)
							return nil, 0, d.reader.fail(ErrOverflow)
						}

						target.SetInt(decoded)
						continue
					}
				}
			case planKindFloat32:
				if len(rem) >= 5 && rem[0] == 0xca {
					setFloat32Value(value.Field(field.index), math.Float32frombits(binary.BigEndian.Uint32(rem[1:5])))
					pos += 5
					continue
				}
			}

			_ = bb.Next(pos)
			if err = d.decodeScalarFieldSlow(value.Field(field.index), field.decodeKind); err != nil {
				return nil, 0, err
			}

			raw = bb.Bytes()
			pos = 0
			continue
		}

		var childPlan = field.plan
		if !childPlan.initialized.Load() {
			childPlan.once.Do(childPlan.initialize)
		}

		if childPlan.decodeKind == planKindStruct {
			if err = d.visit(depth + 1); err != nil {
				_ = bb.Next(pos)
				return nil, 0, err
			}

			if raw, pos, err = d.decodeStructBufferCursor(value.Field(field.index), childPlan.fields, childPlan.fieldsByName, depth+1, bb, raw, pos); err != nil {
				return nil, 0, err
			}

			var s = d.reader.state
			if s.err != nil {
				return nil, 0, s.err
			}

			if s.kind != readerKindBytesBuffer || s.reader != bb || s.hasTag || s.eof {
				return nil, 0, d.decodeStructRemaining(value, fields, fieldsByName, depth, index+1, count)
			}

			maxPayload = s.limits.MaxPayloadBytes
			checkPrefix8 = maxPayload >= 7
			continue
		}

		if childPlan.decodeKind == planKindSliceString {
			var target = value.Field(field.index)
			if target.CanAddr() {
				if err = d.visit(depth + 1); err != nil {
					_ = bb.Next(pos)
					return nil, 0, err
				}

				if raw, pos, err = d.decodeStringSliceBufferCursor(target.Addr().Interface().(*[]string), depth+1, bb, raw, pos, maxPayload); err != nil {
					return nil, 0, err
				}

				continue
			}
		}

		_ = bb.Next(pos)
		if err = d.decodePlanned(value.Field(field.index), childPlan, depth+1); err != nil {
			return nil, 0, err
		}

		var s = d.reader.state
		if s.err != nil {
			return nil, 0, s.err
		}

		if s.kind != readerKindBytesBuffer || s.reader != bb || s.hasTag || s.eof {
			return nil, 0, d.decodeStructRemaining(value, fields, fieldsByName, depth, index+1, count)
		}

		maxPayload = s.limits.MaxPayloadBytes
		checkPrefix8 = maxPayload >= 7
		raw = bb.Bytes()
		pos = 0
	}
	return raw, pos, nil
}

func (d *reflectedDecoder) decodeStringSliceBufferCursor(dst *[]string, depth int, bb *bytes.Buffer, raw []byte, pos int, maxPayload uint64) (nextRaw []byte, nextPos int, err error) {
	if pos >= len(raw) {
		_ = bb.Next(pos)
		if err = d.decodeStringSlice(dst, depth); err != nil {
			return nil, 0, err
		}

		return bb.Bytes(), 0, nil
	}

	var tag = raw[pos]
	if tag == 0xc0 {
		*dst = nil
		return raw, pos + 1, nil
	}

	if tag < 0x90 || tag > 0x9f {
		_ = bb.Next(pos)
		if err = d.decodeStringSlice(dst, depth); err != nil {
			return nil, 0, err
		}

		return bb.Bytes(), 0, nil
	}

	var count = uint32(tag & 0x0f)
	pos++
	if uint64(count) > d.remainingVisits {
		_ = bb.Next(pos)
		return nil, 0, d.reader.fail(ErrLimitExceeded)
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			*dst = (*dst)[:0]
			return raw, pos, nil
		}

		*dst = make([]string, 0)
		return raw, pos, nil
	}

	if depth+1 == maximumReflectionDepth {
		_ = bb.Next(pos)
		return nil, 0, d.reader.fail(ErrLimitExceeded)
	}

	d.remainingVisits -= uint64(count)
	var (
		existing = *dst
		oldLen   = len(existing)
		reused   = cap(existing) >= int(count)
		decoded  []string
	)

	if reused {
		decoded = existing[:int(count)]
	} else {
		decoded = make([]string, int(count))
	}

	if count == 1 {
		if item, step, ok := decodeFixstrFast(raw[pos:], maxPayload); ok {
			decoded[0] = item
			pos += step
		} else {
			_ = bb.Next(pos)
			if decoded[0], err = d.reader.DecodeString(); err != nil {
				return nil, 0, err
			}

			raw = bb.Bytes()
			pos = 0
		}
	} else {
		if raw, pos, err = d.decodeStringSliceBufferCursorBatched(decoded, bb, raw, pos, maxPayload); err != nil {
			return nil, 0, err
		}
	}

	if reused && int(count) < oldLen {
		clear(existing[int(count):oldLen])
	}

	*dst = decoded
	return raw, pos, nil
}

func (d *reflectedDecoder) decodeStringSliceBufferCursorBatched(decoded []string, bb *bytes.Buffer, raw []byte, pos int, maxPayload uint64) (nextRaw []byte, nextPos int, err error) {
	var (
		slabBuf [512]byte
		indices [15]int
		ends    [15]uint16
		used    int
		pending int
	)

	for index := range decoded {
		if span, step, ok := decodeFixstrBytesFast(raw[pos:], maxPayload); ok {
			pos += step
			var size = len(span)
			if size == 0 {
				decoded[index] = ""
				continue
			}

			copy(slabBuf[used:], span)
			used += size
			indices[pending] = index
			ends[pending] = uint16(used)
			pending++
			continue
		}

		_ = bb.Next(pos)
		if decoded[index], err = d.reader.DecodeString(); err != nil {
			return nil, 0, err
		}

		raw = bb.Bytes()
		pos = 0
	}
	if pending > 0 {
		flushStringSliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
	}

	return raw, pos, nil
}

func (d *reflectedDecoder) decodeStructReader(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int, br *bytes.Reader) (err error) {
	var (
		buf [512]byte
		pos int
		n   int
	)

	n, _ = br.Read(buf[:])
	if pos, n, err = d.decodeStructReaderCursor(value, fields, fieldsByName, depth, br, &buf, 0, n); err != nil {
		return err
	}

	rewindReaderBuf(br, pos, n)
	return nil
}

func (d *reflectedDecoder) decodeStructReaderCursor(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int, br *bytes.Reader, buf *[512]byte, pos int, n int) (nextPos int, nextN int, err error) {
	var (
		count        uint32
		step         int
		ok           bool
		maxPayload   = d.reader.state.limits.MaxPayloadBytes
		checkPrefix8 = maxPayload >= 7
	)

	if n-pos < 5 && br.Len() > 0 {
		pos, n = refillReaderBuf(br, buf, pos, n)
	}

	if count, step, ok = decodeMapHeaderFast(buf[pos:n]); ok {
		pos += step
	} else {
		rewindReaderBuf(br, pos, n)
		pos = 0
		n = 0
		if count, err = d.reader.DecodeMapHeader(); err != nil {
			return 0, 0, err
		}
	}

	d.started = true
	if uint64(count)*2 > d.remainingVisits {
		rewindReaderBuf(br, pos, n)
		return 0, 0, d.reader.fail(ErrLimitExceeded)
	}

	if count > 0 && depth+1 == maximumReflectionDepth {
		rewindReaderBuf(br, pos, n)
		return 0, 0, d.reader.fail(ErrLimitExceeded)
	}

	for index := uint32(0); index < count; index++ {
		if d.remainingVisits == 0 {
			rewindReaderBuf(br, pos, n)
			return 0, 0, d.reader.fail(ErrLimitExceeded)
		}

		d.remainingVisits--
		if n-pos < 32 && br.Len() > 0 {
			pos, n = refillReaderBuf(br, buf, pos, n)
		}

		var field *reflectionField
		if checkPrefix8 && int(index) < len(fields) {
			var candidate = &fields[index]
			if candidate.keyMask != 0 && n-pos >= 8 && (binary.LittleEndian.Uint64(buf[pos:n])&candidate.keyMask) == candidate.keyPrefix8 {
				field = candidate
				pos += int(candidate.keyLen)
			}
		}

		if field == nil {
			var name []byte
			if name, step, ok = decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
				pos += step
			} else {
				rewindReaderBuf(br, pos, n)
				pos = 0
				n = 0
				if name, err = d.reader.readStringPayload(); err != nil {
					return 0, 0, err
				}
			}

			if int(index) < len(fields) && string(name) == fields[index].name {
				field = &fields[index]
			} else if fieldIndex, found := fieldsByName[string(name)]; found {
				field = &fields[fieldIndex]
			}
		}

		if field == nil {
			if d.remainingVisits == 0 {
				rewindReaderBuf(br, pos, n)
				return 0, 0, d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			rewindReaderBuf(br, pos, n)
			pos = 0
			n = 0
			if err = d.reader.Skip(); err != nil {
				return 0, 0, err
			}

			continue
		}

		if field.decodeKind != planKindGeneric {
			if d.remainingVisits == 0 {
				rewindReaderBuf(br, pos, n)
				return 0, 0, d.reader.fail(ErrLimitExceeded)
			}

			d.remainingVisits--
			if n-pos < 32 && br.Len() > 0 {
				pos, n = refillReaderBuf(br, buf, pos, n)
			}

			var rem = buf[pos:n]
			switch field.decodeKind {
			case planKindUint64:
				if len(rem) > 0 {
					var tag = rem[0]
					if tag <= 0x7f {
						value.Field(field.index).SetUint(uint64(tag))
						pos++
						continue
					}

					var decoded uint64
					if decoded, step, ok = decodeTaggedUint64Fast(tag, rem[1:]); ok {
						value.Field(field.index).SetUint(decoded)
						pos += step
						continue
					}
				}
			case planKindInt64:
				if len(rem) > 0 {
					var tag = rem[0]
					if tag <= 0x7f {
						value.Field(field.index).SetInt(int64(tag))
						pos++
						continue
					}

					if tag >= 0xe0 {
						value.Field(field.index).SetInt(int64(int8(tag)))
						pos++
						continue
					}

					if tag >= 0xd0 && tag <= 0xd3 {
						var decoded int64
						if decoded, step, ok = decodeTaggedSignedInt64Fast(tag, rem[1:]); ok {
							value.Field(field.index).SetInt(decoded)
							pos += step
							continue
						}
					} else if tag >= 0xcc && tag <= 0xce {
						var unsigned uint64
						if unsigned, step, ok = decodeTaggedUint64Fast(tag, rem[1:]); ok {
							value.Field(field.index).SetInt(int64(unsigned))
							pos += step
							continue
						}
					}
				}
			case planKindString:
				var decoded string
				if decoded, step, ok = decodeFixstrFast(rem, maxPayload); ok {
					value.Field(field.index).SetString(decoded)
					pos += step
					continue
				}

				if len(rem) >= 2 && rem[0] == 0xd9 {
					var length = int(rem[1])
					if uint64(length) <= maxPayload && len(rem)-2 >= length {
						value.Field(field.index).SetString(string(rem[2 : 2+length]))
						pos += 2 + length
						continue
					}
				}
			case planKindBool:
				if len(rem) > 0 && (rem[0] == 0xc2 || rem[0] == 0xc3) {
					value.Field(field.index).SetBool(rem[0] == 0xc3)
					pos++
					continue
				}
			case planKindFloat64:
				if len(rem) >= 9 && rem[0] == 0xcb {
					value.Field(field.index).SetFloat(math.Float64frombits(binary.BigEndian.Uint64(rem[1:9])))
					pos += 9
					continue
				}

				if len(rem) >= 5 && rem[0] == 0xca {
					value.Field(field.index).SetFloat(float64(math.Float32frombits(binary.BigEndian.Uint32(rem[1:5]))))
					pos += 5
					continue
				}
			case planKindUint:
				if len(rem) > 0 {
					var (
						tag     = rem[0]
						decoded uint64
					)

					if tag <= 0x7f {
						decoded = uint64(tag)
						step = 1
						ok = true
					} else {
						decoded, step, ok = decodeTaggedUint64Fast(tag, rem[1:])
					}

					if ok {
						pos += step
						var target = value.Field(field.index)
						if target.OverflowUint(decoded) {
							rewindReaderBuf(br, pos, n)
							return 0, 0, d.reader.fail(ErrOverflow)
						}

						target.SetUint(decoded)
						continue
					}
				}
			case planKindInt:
				if len(rem) > 0 {
					var (
						tag     = rem[0]
						decoded int64
					)

					if tag <= 0x7f {
						decoded = int64(tag)
						step = 1
						ok = true
					} else if tag >= 0xe0 {
						decoded = int64(int8(tag))
						step = 1
						ok = true
					} else if tag >= 0xd0 && tag <= 0xd3 {
						decoded, step, ok = decodeTaggedSignedInt64Fast(tag, rem[1:])
					} else if tag >= 0xcc && tag <= 0xce {
						var unsigned uint64
						if unsigned, step, ok = decodeTaggedUint64Fast(tag, rem[1:]); ok {
							decoded = int64(unsigned)
						}
					} else {
						ok = false
					}

					if ok {
						pos += step
						var target = value.Field(field.index)
						if target.OverflowInt(decoded) {
							rewindReaderBuf(br, pos, n)
							return 0, 0, d.reader.fail(ErrOverflow)
						}

						target.SetInt(decoded)
						continue
					}
				}
			case planKindFloat32:
				if len(rem) >= 5 && rem[0] == 0xca {
					setFloat32Value(value.Field(field.index), math.Float32frombits(binary.BigEndian.Uint32(rem[1:5])))
					pos += 5
					continue
				}
			}

			rewindReaderBuf(br, pos, n)
			pos = 0
			n = 0
			if err = d.decodeScalarFieldSlow(value.Field(field.index), field.decodeKind); err != nil {
				return 0, 0, err
			}

			continue
		}

		var childPlan = field.plan
		if !childPlan.initialized.Load() {
			childPlan.once.Do(childPlan.initialize)
		}

		if childPlan.decodeKind == planKindStruct {
			if err = d.visit(depth + 1); err != nil {
				rewindReaderBuf(br, pos, n)
				return 0, 0, err
			}

			if pos, n, err = d.decodeStructReaderCursor(value.Field(field.index), childPlan.fields, childPlan.fieldsByName, depth+1, br, buf, pos, n); err != nil {
				return 0, 0, err
			}

			var s = d.reader.state
			if s.err != nil {
				return 0, 0, s.err
			}

			if s.kind != readerKindBytesReader || s.reader != br || s.hasTag || s.eof {
				return 0, 0, d.decodeStructRemaining(value, fields, fieldsByName, depth, index+1, count)
			}

			maxPayload = s.limits.MaxPayloadBytes
			checkPrefix8 = maxPayload >= 7
			continue
		}

		if childPlan.decodeKind == planKindSliceString {
			var target = value.Field(field.index)
			if target.CanAddr() {
				if err = d.visit(depth + 1); err != nil {
					rewindReaderBuf(br, pos, n)
					return 0, 0, err
				}

				if pos, n, err = d.decodeStringSliceReaderCursor(target.Addr().Interface().(*[]string), depth+1, br, buf, pos, n, maxPayload); err != nil {
					return 0, 0, err
				}

				continue
			}
		}

		rewindReaderBuf(br, pos, n)
		pos = 0
		n = 0
		if err = d.decodePlanned(value.Field(field.index), childPlan, depth+1); err != nil {
			return 0, 0, err
		}

		var s = d.reader.state
		if s.err != nil {
			return 0, 0, s.err
		}

		if s.kind != readerKindBytesReader || s.reader != br || s.hasTag || s.eof {
			return 0, 0, d.decodeStructRemaining(value, fields, fieldsByName, depth, index+1, count)
		}

		maxPayload = s.limits.MaxPayloadBytes
		checkPrefix8 = maxPayload >= 7
	}
	return pos, n, nil
}

func (d *reflectedDecoder) decodeStringSliceReaderCursor(dst *[]string, depth int, br *bytes.Reader, buf *[512]byte, pos int, n int, maxPayload uint64) (nextPos int, nextN int, err error) {
	if pos >= n && br.Len() > 0 {
		pos, n = refillReaderBuf(br, buf, pos, n)
	}

	if pos >= n {
		rewindReaderBuf(br, pos, n)
		return 0, 0, d.decodeStringSlice(dst, depth)
	}

	var tag = buf[pos]
	if tag == 0xc0 {
		*dst = nil
		return pos + 1, n, nil
	}

	if tag < 0x90 || tag > 0x9f {
		rewindReaderBuf(br, pos, n)
		return 0, 0, d.decodeStringSlice(dst, depth)
	}

	var count = uint32(tag & 0x0f)
	pos++
	if uint64(count) > d.remainingVisits {
		rewindReaderBuf(br, pos, n)
		return 0, 0, d.reader.fail(ErrLimitExceeded)
	}

	if count == 0 {
		if *dst != nil {
			clear(*dst)
			*dst = (*dst)[:0]
			return pos, n, nil
		}

		*dst = make([]string, 0)
		return pos, n, nil
	}

	if depth+1 == maximumReflectionDepth {
		rewindReaderBuf(br, pos, n)
		return 0, 0, d.reader.fail(ErrLimitExceeded)
	}

	d.remainingVisits -= uint64(count)
	var (
		existing = *dst
		oldLen   = len(existing)
		reused   = cap(existing) >= int(count)
		decoded  []string
	)

	if reused {
		decoded = existing[:int(count)]
	} else {
		decoded = make([]string, int(count))
	}

	if count == 1 {
		if n-pos < 32 && br.Len() > 0 {
			pos, n = refillReaderBuf(br, buf, pos, n)
		}

		if item, step, ok := decodeFixstrFast(buf[pos:n], maxPayload); ok {
			decoded[0] = item
			pos += step
		} else {
			rewindReaderBuf(br, pos, n)
			pos = 0
			n = 0
			if decoded[0], err = d.reader.DecodeString(); err != nil {
				return 0, 0, err
			}
		}
	} else {
		if pos, n, err = d.decodeStringSliceReaderCursorBatched(decoded, br, buf, pos, n, maxPayload); err != nil {
			return 0, 0, err
		}
	}

	if reused && int(count) < oldLen {
		clear(existing[int(count):oldLen])
	}

	*dst = decoded
	return pos, n, nil
}

func (d *reflectedDecoder) decodeStringSliceReaderCursorBatched(decoded []string, br *bytes.Reader, buf *[512]byte, pos int, n int, maxPayload uint64) (nextPos int, nextN int, err error) {
	var (
		slabBuf [512]byte
		indices [15]int
		ends    [15]uint16
		used    int
		pending int
	)

	for index := range decoded {
		if n-pos < 32 && br.Len() > 0 {
			pos, n = refillReaderBuf(br, buf, pos, n)
		}

		if span, step, ok := decodeFixstrBytesFast(buf[pos:n], maxPayload); ok {
			pos += step
			var size = len(span)
			if size == 0 {
				decoded[index] = ""
				continue
			}

			copy(slabBuf[used:], span)
			used += size
			indices[pending] = index
			ends[pending] = uint16(used)
			pending++
			continue
		}

		rewindReaderBuf(br, pos, n)
		pos = 0
		n = 0
		if decoded[index], err = d.reader.DecodeString(); err != nil {
			return 0, 0, err
		}
	}
	if pending > 0 {
		flushStringSliceSlab(decoded, slabBuf[:used], indices[:pending], ends[:pending], pending)
	}

	return pos, n, nil
}

func (d *reflectedDecoder) decodeAny(depth int) (value any, err error) {
	if err = d.visit(depth); err != nil {
		return nil, err
	}

	var tag byte
	if tag, err = d.reader.peekTag(); err != nil {
		return nil, err
	}

	d.started = true
	if tag == 0xc0 {
		if err = d.reader.DecodeNil(); err != nil {
			return nil, err
		}

		return nil, nil
	}

	return d.decodeAnyValue(tag, depth)
}

func (d *reflectedDecoder) decodeAnyValue(tag byte, depth int) (value any, err error) {
	if tag == 0xc0 || tag == 0xc1 || tag >= 0xc7 && tag <= 0xc9 || tag >= 0xd4 && tag <= 0xd8 {
		return nil, d.reader.fail(readTypeError(tag))
	}

	if err = d.visit(depth + 1); err != nil {
		return nil, err
	}

	switch {
	case tag <= 0x7f || tag >= 0xcc && tag <= 0xcf:
		return d.reader.DecodeUint64()
	case tag >= 0xe0 || tag >= 0xd0 && tag <= 0xd3:
		return d.reader.DecodeInt64()
	case tag == 0xc2 || tag == 0xc3:
		return d.reader.DecodeBool()
	case tag == 0xca:
		return d.reader.DecodeFloat32()
	case tag == 0xcb:
		return d.reader.DecodeFloat64()
	case tag >= 0xa0 && tag <= 0xbf || tag >= 0xd9 && tag <= 0xdb:
		return d.reader.DecodeString()
	case tag >= 0xc4 && tag <= 0xc6:
		return d.reader.DecodeBytes()
	case tag >= 0x90 && tag <= 0x9f || tag == 0xdc || tag == 0xdd:
		var slice []any
		if err = d.decodeAnySliceBody(&slice, depth+1); err != nil {
			return nil, err
		}

		return slice, nil
	case tag >= 0x80 && tag <= 0x8f || tag == 0xde || tag == 0xdf:
		var mapping map[any]any
		if err = d.decodeMapAnyAnyBody(&mapping, depth+1); err != nil {
			return nil, err
		}

		return mapping, nil
	default:
		return nil, d.reader.fail(readTypeError(tag))
	}
}

func (d *reflectedDecoder) decodeInterface(_ *reflectionPlan, value reflect.Value, tag byte, depth int) (err error) {
	if !value.IsNil() && value.Elem().Kind() == reflect.Pointer && !value.Elem().IsNil() {
		return d.decode(value.Elem(), depth+1)
	}

	if value.NumMethod() != 0 {
		return d.reader.fail(ErrUnsupportedType)
	}

	var decoded any
	if decoded, err = d.decodeAnyValue(tag, depth); err != nil {
		return err
	}

	value.Set(reflect.ValueOf(decoded))
	return nil
}
