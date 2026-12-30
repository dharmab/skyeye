package terrains

import (
	"testing"

	"github.com/paulmach/orb"
	"github.com/stretchr/testify/assert"
)

func TestClosest(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		point    orb.Point
		expected string
	}{
		{name: "Tbilisi", point: orb.Point{44.95, 41.67}, expected: Caucasus},
		{name: "Anapa", point: orb.Point{37.35, 45.00}, expected: Caucasus},
		{name: "Nellis", point: orb.Point{-115.03, 36.24}, expected: Nevada},
		{name: "Al Dhafra", point: orb.Point{54.55, 24.25}, expected: PersianGulf},
		{name: "Carpiquet", point: orb.Point{-0.45, 49.17}, expected: Normandy},
		{name: "Dunkirk", point: orb.Point{2.25, 51.05}, expected: TheChannel},
		{name: "Incirlik", point: orb.Point{35.43, 37.00}, expected: Syria},
		{name: "Akrotiri", point: orb.Point{32.99, 34.59}, expected: Syria},
		{name: "Andersen", point: orb.Point{144.93, 13.58}, expected: MarianaIslands},
		{name: "Mount Pleasant", point: orb.Point{-58.45, -51.82}, expected: SouthAtlantic},
		{name: "Punta Arenas", point: orb.Point{-70.85, -53.00}, expected: SouthAtlantic},
		{name: "Cairo", point: orb.Point{31.41, 30.12}, expected: Sinai},
		{name: "Bodo", point: orb.Point{14.37, 67.27}, expected: Kola},
		{name: "Murmansk", point: orb.Point{32.75, 68.78}, expected: Kola},
		{name: "Kandahar", point: orb.Point{65.85, 31.51}, expected: Afghanistan},
		{name: "Baghdad", point: orb.Point{44.23, 33.26}, expected: Iraq},
		{name: "Cold War Germany blue bullseye", point: orb.Point{10.612503, 51.7997976}, expected: ColdWarGermany},
		{name: "Cold War Germany red bullseye", point: orb.Point{10.7234865, 52.0063754}, expected: ColdWarGermany},
		{name: "Ramstein", point: orb.Point{7.60, 49.44}, expected: ColdWarGermany},
		{name: "Berlin", point: orb.Point{13.40, 52.47}, expected: ColdWarGermany},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.expected, Closest(tc.point).Name)
		})
	}
}
