package messagepack

type safetyValMapHook map[string]int64

// EncodeMessagePack writes the hook marker instead of the underlying value.
func (v safetyValMapHook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("val-map-hook")
}
