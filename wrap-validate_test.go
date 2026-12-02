package restapiclient

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateRequestInput(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		type Valid struct {
			_ string `api:"httpmethod:GET"`
		}
		require.NoError(t, ValidateRequestInput[Valid]())
	})
	t.Run("Invalid", func(t *testing.T) {
		type Invalid struct {
			_ string `api:"bogus"`
		}
		require.Error(t, ValidateRequestInput[Invalid]())
	})
}

func TestMustValidateRequestInput(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		type Valid struct {
			_ string `api:"httpmethod:GET"`
		}
		MustValidateRequestInput[Valid]()
	})
	t.Run("Invalid", func(t *testing.T) {
		type Invalid struct {
			_ string `api:"bogus"`
		}
		require.Panics(t, func() {
			MustValidateRequestInput[Invalid]()
		})
	})
}
