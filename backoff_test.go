package restapiclient

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/tekkamanendless/httperror"
)

func TestDefaultBackOffIsPermanentErrorFunction(t *testing.T) {
	rows := []struct {
		description string
		input       error
		output      bool
	}{
		{
			description: "context canceled",
			input:       context.Canceled,
			output:      true,
		},
		{
			description: "context deadline exceeded",
			input:       context.DeadlineExceeded,
			output:      true,
		},
		{
			description: "too early",
			input:       httperror.ErrStatusTooEarly,
			output:      false,
		},
		{
			description: "too many requests",
			input:       httperror.ErrStatusTooManyRequests,
			output:      false,
		},
		{
			description: "internal server error",
			input:       httperror.ErrStatusInternalServerError,
			output:      false,
		},
		{
			description: "bad gateway",
			input:       httperror.ErrStatusBadGateway,
			output:      false,
		},
		{
			description: "service unavailable",
			input:       httperror.ErrStatusServiceUnavailable,
			output:      false,
		},
		{
			description: "gateway timeout",
			input:       httperror.ErrStatusGatewayTimeout,
			output:      false,
		},
		{
			description: "other error",
			input:       fmt.Errorf("test"),
			output:      true,
		},
	}
	for rowIndex, row := range rows {
		t.Run(fmt.Sprintf("%d/%s", rowIndex, row.description), func(t *testing.T) {
			output := DefaultBackOffIsPermanentErrorFunction(row.input)
			assert.Equal(t, row.output, output)
		})
	}
}
