package messagepack

type safetyPtrMapHook map[string]int64

func (v *safetyPtrMapHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("ptr-map-hook")
}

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
