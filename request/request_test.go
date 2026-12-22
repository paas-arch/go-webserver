package request

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJSONBody_limitsBodySize(t *testing.T) {
	decode := func(valueBytes int) error {
		body := `{"value":"` + strings.Repeat("a", valueBytes) + `"}`
		req, err := NewRequest(httptest.NewRequest("POST", "/", strings.NewReader(body)))
		require.NoError(t, err)

		var dst struct{ Value string }
		return req.JSONBody(&dst)
	}

	require.NoError(t, decode(1024))
	require.Error(t, decode(maxBodyBytes))
}

func TestJSONBody_limitFromContext(t *testing.T) {
	decode := func(limit int64) error {
		r := httptest.NewRequest("POST", "/", strings.NewReader(`{"value":"`+strings.Repeat("a", 2*maxBodyBytes)+`"}`))
		req, err := NewRequest(r.WithContext(WithMaxBody(r.Context(), limit)))
		require.NoError(t, err)

		var dst struct{ Value string }
		return req.JSONBody(&dst)
	}

	require.NoError(t, decode(4*maxBodyBytes))
	require.Error(t, decode(1024))
}
