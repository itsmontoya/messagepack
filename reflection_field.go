package messagepack

// reflectionField binds a struct field to cached wire metadata and its type plan.
type reflectionField struct {
	index      int
	name       string
	prefix     []byte
	prefix8    uint64
	keyPrefix8 uint64
	keyMask    uint64
	plan       *reflectionPlan
	keyLen     uint8
	encodeKind uint8
	decodeKind uint8
}
