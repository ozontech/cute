package errors

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStatusCodeError(t *testing.T) {
	err := NewStatusCodeError("Assert response code", "Response code expect 200, but was 500", 500, 200)

	var statusErr StatusCodeError
	require.True(t, errors.As(err, &statusErr))
	require.True(t, statusErr.IsStatusCodeError())
	require.Equal(t, "Assert response code", statusErr.GetName())

	otherErr := NewAssertError("Assert body", "body mismatch", "a", "b")
	require.False(t, errors.As(otherErr, &statusErr))
}
