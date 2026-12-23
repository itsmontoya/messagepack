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
		for index := range decoded {
			if decoded[index], err = d.decodeAny(depth + 1); err != nil {
				return err
			}
		}
		if reused && int(count) < oldLen {
			clear(existing[int(count):oldLen])
		}

		*dst = decoded
		return nil
	}

	decoded = make([]any, 0, maxInitialSliceCap)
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
	if s != nil && s.err == nil && !s.eof && !s.hasTag && s.kind != readerKindGeneric {
		if s.kind == readerKindBytesReader {
			if br, ok := s.reader.(*bytes.Reader); ok {
				return d.decodeStructReader(value, fields, fieldsByName, depth, br)
			}
		} else if bb, ok := s.reader.(*bytes.Buffer); ok {
			return d.decodeStructBuffer(value, fields, fieldsByName, depth, bb)
		}
	}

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
		count      uint32
		step       int
		ok         bool
		maxPayload = d.reader.state.limits.MaxPayloadBytes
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

		var field *reflectionField
		if int(index) < len(fields) && string(name) == fields[index].name {
			field = &fields[index]
		} else if fieldIndex, found := fieldsByName[string(name)]; found {
			field = &fields[fieldIndex]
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

	for index := range decoded {
		if item, step, ok := decodeFixstrFast(raw[pos:], maxPayload); ok {
			decoded[index] = item
			pos += step
			continue
		}

		_ = bb.Next(pos)
		if decoded[index], err = d.reader.DecodeString(); err != nil {
			return nil, 0, err
		}

		raw = bb.Bytes()
		pos = 0
	}
	if reused && int(count) < oldLen {
		clear(existing[int(count):oldLen])
	}

	*dst = decoded
	return raw, pos, nil
}

func (d *reflectedDecoder) decodeStructReader(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int, br *bytes.Reader) (err error) {
	var (
		buf [256]byte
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

func (d *reflectedDecoder) decodeStructReaderCursor(value reflect.Value, fields []reflectionField, fieldsByName map[string]int, depth int, br *bytes.Reader, buf *[256]byte, pos int, n int) (nextPos int, nextN int, err error) {
	var (
		count      uint32
		step       int
		ok         bool
		maxPayload = d.reader.state.limits.MaxPayloadBytes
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

		var field *reflectionField
		if int(index) < len(fields) && string(name) == fields[index].name {
			field = &fields[index]
		} else if fieldIndex, found := fieldsByName[string(name)]; found {
			field = &fields[fieldIndex]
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
	}
	return pos, n, nil
}

func (d *reflectedDecoder) decodeStringSliceReaderCursor(dst *[]string, depth int, br *bytes.Reader, buf *[256]byte, pos int, n int, maxPayload uint64) (nextPos int, nextN int, err error) {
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

	for index := range decoded {
		if n-pos < 32 && br.Len() > 0 {
			pos, n = refillReaderBuf(br, buf, pos, n)
		}

		if item, step, ok := decodeFixstrFast(buf[pos:n], maxPayload); ok {
			decoded[index] = item
			pos += step
			continue
		}

		rewindReaderBuf(br, pos, n)
		pos = 0
		n = 0
		if decoded[index], err = d.reader.DecodeString(); err != nil {
			return 0, 0, err
		}
	}
	if reused && int(count) < oldLen {
		clear(existing[int(count):oldLen])
	}

	*dst = decoded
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
