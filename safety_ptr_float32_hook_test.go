package messagepack

type safetyPtrFloat32Hook float32

// EncodeMessagePack writes the hook marker instead of the underlying value.
func (v *safetyPtrFloat32Hook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("ptr-f32-hook")
}

// DecodeMessagePack checks the hook marker before replacing the value.
func (v *safetyPtrFloat32Hook) DecodeMessagePack(r Reader) (err error) {
	var text string
	if text, err = r.DecodeString(); err != nil {
		return err
	}

	if text != "ptr-f32-hook" {
		return ErrInvalidFormat
	}

	*v = safetyPtrFloat32Hook(12.5)
	return nil
}
