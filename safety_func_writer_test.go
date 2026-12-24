package messagepack

type safetyFuncWriter func(p []byte) (n int, err error)

// Write forwards the write to the configured callback.
func (w safetyFuncWriter) Write(p []byte) (n int, err error) {
	return w(p)
}
