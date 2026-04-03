package config

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAutoApproveConfigParsing(t *testing.T) {
	t.Run("autoApprove defaults to false", func(t *testing.T) {
		data := `{}`
		var c Config
		err := json.Unmarshal([]byte(data), &c)
		require.NoError(t, err)
		assert.False(t, c.AutoApprove)
	})

	t.Run("autoApprove set to true", func(t *testing.T) {
		data := `{"autoApprove": true}`
		var c Config
		err := json.Unmarshal([]byte(data), &c)
		require.NoError(t, err)
		assert.True(t, c.AutoApprove)
	})

	t.Run("autoApprove set to false explicitly", func(t *testing.T) {
		data := `{"autoApprove": false}`
		var c Config
		err := json.Unmarshal([]byte(data), &c)
		require.NoError(t, err)
		assert.False(t, c.AutoApprove)
	})

	t.Run("autoApprove roundtrips through JSON", func(t *testing.T) {
		c := Config{AutoApprove: true}
		b, err := json.Marshal(c)
		require.NoError(t, err)

		var parsed Config
		err = json.Unmarshal(b, &parsed)
		require.NoError(t, err)
		assert.True(t, parsed.AutoApprove)
	})
}
