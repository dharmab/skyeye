// Package terrains contains data for DCS World terrain maps.
package terrains

import (
	"math"

	"github.com/dharmab/skyeye/pkg/spatial/projections"
	"github.com/paulmach/orb"
	"github.com/paulmach/orb/geo"
)

// Terrain name constants for DCS World maps.
const (
	Caucasus       = "Caucasus"
	Nevada         = "Nevada"
	PersianGulf    = "PersianGulf"
	Normandy       = "Normandy"
	TheChannel     = "TheChannel"
	Syria          = "Syria"
	MarianaIslands = "MarianaIslands"
	SouthAtlantic  = "SouthAtlantic"
	Sinai          = "Sinai"
	Kola           = "Kola"
	Afghanistan    = "Afghanistan"
	Iraq           = "Iraq"
	ColdWarGermany = "GermanyCW"
)

// All contains all known DCS terrains with their Transverse Mercator projection parameters.
// Parameters are sourced from pydcs (https://github.com/pydcs/dcs) and
// dcs-web-editor-mono (https://github.com/DCS-Web-Editor/dcs-web-editor-mono).
// Centers are the midpoints of the airfield locations in pydcs, except Iraq, which is not in pydcs and uses Baghdad.
var All = []Terrain{
	{Name: Caucasus, Center: orb.Point{41.2, 43.4}, CentralMeridian: 33, FalseEasting: -99517, FalseNorthing: -4998115},
	{Name: Nevada, Center: orb.Point{-116.1, 36.8}, CentralMeridian: -117, FalseEasting: -193996.81, FalseNorthing: -4410028.064},
	{Name: PersianGulf, Center: orb.Point{55.2, 27.0}, CentralMeridian: 57, FalseEasting: 75756, FalseNorthing: -2894933},
	{Name: Normandy, Center: orb.Point{0.0, 50.0}, CentralMeridian: -3, FalseEasting: -195526, FalseNorthing: -5484813},
	{Name: TheChannel, Center: orb.Point{1.3, 50.8}, CentralMeridian: 3, FalseEasting: 99376, FalseNorthing: -5636889},
	{Name: Syria, Center: orb.Point{36.3, 34.6}, CentralMeridian: 39, FalseEasting: 282801, FalseNorthing: -3879866},
	{Name: MarianaIslands, Center: orb.Point{145.2, 15.8}, CentralMeridian: 147, FalseEasting: 238418, FalseNorthing: -1491840},
	{Name: SouthAtlantic, Center: orb.Point{-65.2, -51.7}, CentralMeridian: -57, FalseEasting: 147640, FalseNorthing: 5815417},
	{Name: Sinai, Center: orb.Point{33.2, 30.2}, CentralMeridian: 33, FalseEasting: 169222, FalseNorthing: -3325313},
	{Name: Kola, Center: orb.Point{24.3, 68.0}, CentralMeridian: 21, FalseEasting: -62702, FalseNorthing: -7543625},
	{Name: Afghanistan, Center: orb.Point{66.2, 33.5}, CentralMeridian: 63, FalseEasting: -300150, FalseNorthing: -3759657},
	{Name: Iraq, Center: orb.Point{44.4, 33.3}, CentralMeridian: 45, FalseEasting: 72290, FalseNorthing: -3680057},
	{Name: ColdWarGermany, Center: orb.Point{11.1, 52.1}, CentralMeridian: 21, FalseEasting: 35427.62, FalseNorthing: -6061633.13},
}

// scaleFactor is the scale factor at the central meridian (k_0) used by all DCS terrains.
// This is the standard UTM scale factor.
const scaleFactor = 0.9996

// Terrain represents a DCS World terrain/map with its Transverse Mercator projection parameters.
type Terrain struct {
	// Name is the terrain identifier.
	Name string
	// Center is the approximate geographic center of the playable area. It is only used for terrain selection.
	Center orb.Point
	// CentralMeridian is the longitude of the projection's central meridian in degrees.
	// This may be far from the playable area, so it must not be used to locate the terrain.
	CentralMeridian float64
	// FalseEasting is added to all X coordinates in meters.
	FalseEasting float64
	// FalseNorthing is added to all Y coordinates in meters.
	FalseNorthing float64
}

// Projection returns a Transverse Mercator projection configured for this terrain.
func (t Terrain) Projection() *projections.TransverseMercator {
	return projections.NewTransverseMercator(
		projections.WithCentralMeridian(t.CentralMeridian),
		projections.WithScaleFactor(scaleFactor),
		projections.WithFalseEasting(t.FalseEasting),
		projections.WithFalseNorthing(t.FalseNorthing),
	)
}

// Closest returns the terrain whose center is closest to the given point.
// This is used to determine which Transverse Mercator projection to use
// when the terrain is not explicitly known (e.g., when Tacview doesn't export MapId).
func Closest(point orb.Point) Terrain {
	var closest Terrain
	minDistance := math.MaxFloat64

	for _, terrain := range All {
		distance := geo.Distance(point, terrain.Center)
		if distance < minDistance {
			minDistance = distance
			closest = terrain
		}
	}

	return closest
}
