package errors

// StatusCodeError is an error returned when the HTTP response status code
// does not match the expected status code.
type StatusCodeError interface {
	AssertError
	IsStatusCodeError() bool
}

type statusCodeError struct {
	AssertError
}

func (e *statusCodeError) IsStatusCodeError() bool {
	return true
}

func (e *statusCodeError) Unwrap() error {
	return e.AssertError
}

// NewStatusCodeError creates a StatusCodeError wrapping an AssertError.
func NewStatusCodeError(name, message string, actual, expected interface{}) StatusCodeError {
	return &statusCodeError{
		AssertError: NewAssertError(name, message, actual, expected).(AssertError),
	}
}
