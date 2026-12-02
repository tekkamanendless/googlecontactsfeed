package googlecontactsfeed

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClient(t *testing.T) {
	client := NewClient(WithDomain("example.com"))
	require.NotNil(t, client)
}
