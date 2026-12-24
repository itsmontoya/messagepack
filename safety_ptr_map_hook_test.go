package messagepack

type safetyPtrMapHook map[string]int64

// EncodeMessagePack writes the hook marker instead of the underlying value.
func (v *safetyPtrMapHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("ptr-map-hook")
}

// DecodeMessagePack checks the hook marker before replacing the value.
func (v *safetyPtrMapHook) DecodeMessagePack(r Reader) (err error) {
	var text string
	if text, err = r.DecodeString(); err != nil {
		return err
	}

	if text != "ptr-map-hook" {
		return ErrInvalidFormat
	}

	*v = safetyPtrMapHook{"hook": 7}
	return nil
}
