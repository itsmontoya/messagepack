package messagepack

type safetyPtrFloat32Hook float32

func (v *safetyPtrFloat32Hook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("ptr-f32-hook")
}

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
