package resource

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDashboardObjectImport(t *testing.T) {
	raw := json.RawMessage(`{ "z": 9007199254740993, "a": { "title": "Usage", "collapsed": false } }`)
	require.Equal(t, `{"a":{"collapsed":false,"title":"Usage"},"z":9007199254740993}`, dashboardObjectState(raw).ValueString())
	require.Equal(t, "{}", dashboardObjectState(nil).ValueString())
	require.Equal(t, "{}", dashboardObjectState(json.RawMessage("null")).ValueString())
}
