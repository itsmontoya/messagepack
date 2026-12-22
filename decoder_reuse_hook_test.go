package messagepack

// decoderReuseHook exercises typed scalar Encodee/Decodee hooks without heap allocation.
type decoderReuseHook struct {
	ID     int64
	Count  uint64
	Score  float64
	Active bool
}

// EncodeMessagePack writes the scalar fields as a fixed-size MessagePack array.
func (h *decoderReuseHook) EncodeMessagePack(w Writer) (err error) {
	if err = w.EncodeArrayHeader(4); err != nil {
		return err
	}

	if err = w.EncodeInt64(h.ID); err != nil {
		return err
	}

	if err = w.EncodeUint64(h.Count); err != nil {
		return err
	}

	if err = w.EncodeFloat64(h.Score); err != nil {
		return err
	}

	return w.EncodeBool(h.Active)
}

// DecodeMessagePack reads the scalar fields from a fixed-size MessagePack array.
func (h *decoderReuseHook) DecodeMessagePack(r Reader) (err error) {
	var count uint32
	if count, err = r.DecodeArrayHeader(); err != nil {
		return err
	}

	if count != 4 {
		return ErrTypeMismatch
	}

	if h.ID, err = r.DecodeInt64(); err != nil {
		return err
	}

	if h.Count, err = r.DecodeUint64(); err != nil {
		return err
	}

	if h.Score, err = r.DecodeFloat64(); err != nil {
		return err
	}

	if h.Active, err = r.DecodeBool(); err != nil {
		return err
	}

	return nil
}
