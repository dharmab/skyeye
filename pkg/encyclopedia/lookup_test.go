package encyclopedia

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetAircraftDataMirage2000_5(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"M2000-5", "Mirage 2000-5"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, ok := GetAircraftData(name)
			require.True(t, ok)
			assert.Equal(t, "Mirage 2000-5", data.TypeDesignation)
			assert.InDelta(t, SAR2AR1Threat.NauticalMiles(), data.ThreatRadius().NauticalMiles(), 0.001)
			assert.Equal(t, ProbeAndDrogue, data.FuelReceiver())
		})
	}
}
