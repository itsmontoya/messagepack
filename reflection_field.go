package messagepack

// reflectionField binds a struct field to cached wire metadata and its type plan.
type reflectionField struct {
	index      int
	name       string
	prefix     []byte
	plan       *reflectionPlan
	encodeKind uint8
	decodeKind uint8
}
