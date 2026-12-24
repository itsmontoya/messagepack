package messagepack

type safetyPtrSliceHook []int64

func (v *safetyPtrSliceHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("ptr-slice-hook")
}

func (v *safetyPtrSliceHook) DecodeMessagePack(r Reader) (err error) {
	var text string
	if text, err = r.DecodeString(); err != nil {
		return err
	}

	if text != "ptr-slice-hook" {
		return ErrInvalidFormat
	}

	*v = safetyPtrSliceHook{99}
	return nil
}
