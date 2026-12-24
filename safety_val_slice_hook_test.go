package messagepack

type safetyValSliceHook []int64

// EncodeMessagePack writes the hook marker instead of the underlying value.
func (v safetyValSliceHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("val-slice-hook")
}
