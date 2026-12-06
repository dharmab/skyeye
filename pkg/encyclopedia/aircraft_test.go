package encyclopedia

import (
	"reflect"
	"testing"

	"github.com/dharmab/collections/sets"
	"github.com/martinlindhe/unit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVariantsCopyAllFields(t *testing.T) {
	t.Parallel()
	data := Aircraft{
		ACMIShortName:       "Base",
		tags:                sets.Of(FixedWing, Fighter),
		PlatformDesignation: "Platform",
		TypeDesignation:     "Type",
		NATOReportingName:   "NATO",
		OfficialName:        "Official",
		Nickname:            "Nickname",
		threatRadius:        42 * unit.NauticalMile,
		fuelProvider:        FlyingBoom,
		fuelReceiver:        ProbeAndDrogue,
	}

	// Fail if a field is added to Aircraft without being set above, so that
	// the comparison below covers every field.
	value := reflect.ValueOf(data)
	for i := range value.NumField() {
		require.False(t, value.Field(i).IsZero(), "test data must set field %s", value.Type().Field(i).Name)
	}

	testCases := []struct {
		name          string
		acmiShortName string
		expectedName  string
	}{
		{name: "ACMIShortName set", acmiShortName: data.ACMIShortName, expectedName: "BaseSuffix"},
		{name: "ACMIShortName empty", acmiShortName: "", expectedName: "PlatformSuffix"},
	}
	for _, test := range testCases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			base := data
			base.ACMIShortName = test.acmiShortName
			actual := variants(base, map[string]string{"Suffix": "X"})
			require.Len(t, actual, 1)

			expected := data
			expected.ACMIShortName = test.expectedName
			expected.TypeDesignation = "TypeX"
			assert.Equal(t, expected, actual[0])
		})
	}
}
