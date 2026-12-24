package messagepack

type safetyValFloat32Hook float32

// EncodeMessagePack writes the hook marker instead of the underlying value.
func (v safetyValFloat32Hook) EncodeMessagePack(w Writer) (err error) {
	return w.EncodeString("val-f32-hook")
}
