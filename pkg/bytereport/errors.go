package bytereport

// Error is a rendering or input error returned by the native ByteReport engine.
type Error struct {
	Message string
}

func (e *Error) Error() string {
	return "bytereport: " + e.Message
}
