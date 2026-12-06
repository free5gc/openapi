package decode

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

// Patch is a oneOf whose two alternatives have the same Go type: only the data tells them apart.
type Patch struct {
	Items   []PatchItem
	Options []PatchItem
}

type PatchItem struct {
	Op   string `json:"op"`
	Path string `json:"path"`
}

func (Patch) OneOfBranch(data []byte) (int, bool) {
	if bytes.Contains(data, []byte(`"/options/`)) {
		return 1, true
	}
	return 0, true
}

func TestOneOfBranchSelector(t *testing.T) {
	var p Patch
	require.NoError(t, OneOf([]byte(`[{"op":"replace","path":"/options/expiry"}]`), &p))
	require.Nil(t, p.Items)
	require.Equal(t, []PatchItem{{Op: "replace", Path: "/options/expiry"}}, p.Options)

	p = Patch{}
	require.NoError(t, OneOf([]byte(`[{"op":"add","path":"/eventList/-","extra":1}]`), &p))
	require.Equal(t, []PatchItem{{Op: "add", Path: "/eventList/-"}}, p.Items)
	require.Nil(t, p.Options)
}
