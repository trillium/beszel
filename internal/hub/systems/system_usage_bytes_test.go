//go:build testing

package systems

import (
	"testing"

	"github.com/henrygd/beszel/internal/entities/system"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateRecordsMemoryDiskUsedTotal(t *testing.T) {
	const gb = 1024 * 1024 * 1024
	sys, app := newTestSystemWithHub(t)
	for _, tc := range []struct {
		name     string
		stats    system.Stats
		wantMem  []any
		wantDisk []any
	}{
		{
			name:     "byte memory and disk",
			stats:    system.Stats{MemBytes: [4]uint64{16 * gb, 8 * gb, 0, 0}, DiskTotal: 500, DiskUsed: 125.5},
			wantMem:  []any{float64(8 * gb), float64(16 * gb)},
			wantDisk: []any{float64(125.5 * gb), float64(500 * gb)},
		},
		{
			name:     "legacy GB memory",
			stats:    system.Stats{Mem: 4, MemUsed: 1.5},
			wantMem:  []any{float64(1.5 * gb), float64(4 * gb)},
			wantDisk: nil,
		},
		{
			name: "no totals",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := sys.createRecords(&system.CombinedData{Stats: tc.stats, Info: system.Info{MemPct: 50}})
			require.NoError(t, err)
			record, err := app.FindRecordById("systems", sys.Id)
			require.NoError(t, err)
			var info map[string]any
			require.NoError(t, record.UnmarshalJSONField("info", &info))
			assert.Equal(t, 50.0, info["mp"])
			if tc.wantMem == nil {
				assert.NotContains(t, info, "mem")
			} else {
				assert.Equal(t, tc.wantMem, info["mem"])
			}
			if tc.wantDisk == nil {
				assert.NotContains(t, info, "disk")
			} else {
				assert.Equal(t, tc.wantDisk, info["disk"])
			}
		})
	}
}
