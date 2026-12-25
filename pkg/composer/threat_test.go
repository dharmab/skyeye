package composer

import (
	"testing"

	"github.com/dharmab/skyeye/pkg/bearings"
	"github.com/dharmab/skyeye/pkg/brevity"
	"github.com/martinlindhe/unit"
	"github.com/stretchr/testify/assert"
)

// threatGroup is a hostile group at 10,000 feet with fixed values for the properties used in group descriptions.
type threatGroup struct {
	brevity.Group
	braa        *brevity.BRAA
	bullseye    *brevity.Bullseye
	track       brevity.Track
	declaration brevity.Declaration
	contacts    int
	mergedWith  int
}

func (threatGroup) Threat() bool                       { return true }
func (g threatGroup) BRAA() *brevity.BRAA              { return g.braa }
func (g threatGroup) Bullseye() *brevity.Bullseye      { return g.bullseye }
func (threatGroup) Stacks() []brevity.Stack            { return brevity.Stacks(10000 * unit.Foot) }
func (g threatGroup) Track() brevity.Track             { return g.track }
func (g threatGroup) Declaration() brevity.Declaration { return g.declaration }
func (g threatGroup) Contacts() int                    { return g.contacts }
func (g threatGroup) MergedWith() int                  { return g.mergedWith }
func (threatGroup) Platforms() []string                { return []string{"Flanker"} }
func (threatGroup) Heavy() bool                        { return false }
func (threatGroup) High() bool                         { return false }
func (threatGroup) Fast() bool                         { return false }
func (threatGroup) VeryFast() bool                     { return false }

func TestComposeThreatCall(t *testing.T) {
	t.Parallel()
	braa := func(degrees, nauticalMiles float64) *brevity.BRAA {
		return brevity.NewBRAA(
			bearings.NewMagneticBearing(unit.Angle(degrees)*unit.Degree),
			unit.Length(nauticalMiles)*unit.NauticalMile,
			[]unit.Length{10000 * unit.Foot},
			brevity.Hot,
		)
	}

	tests := []struct {
		name     string
		group    threatGroup
		subtitle string
		speech   string
	}{
		{
			name:     "close threat uses cardinal direction and track",
			group:    threatGroup{braa: braa(2, 3), track: brevity.South, declaration: brevity.Hostile, contacts: 1},
			subtitle: "BOLT 1 1, threat north 3, 10000, track south, hostile, Flanker.",
			speech:   "BOLT 1 1, Threat north 3, 10000, track south, hostile, Flanker.",
		},
		{
			name:     "close threat includes number of contacts",
			group:    threatGroup{braa: braa(135, 4), track: brevity.Northwest, declaration: brevity.Hostile, contacts: 2},
			subtitle: "BOLT 1 1, threat southeast 4, 10000, track northwest, hostile, 2 contacts, Flanker.",
			speech:   "BOLT 1 1, Threat southeast 4, 10000, track northwest, hostile, 2 contacts, Flanker.",
		},
		{
			name:     "close threat merged with another friendly omits unknown track",
			group:    threatGroup{braa: braa(270, 4), track: brevity.UnknownDirection, declaration: brevity.Furball, contacts: 1, mergedWith: 1},
			subtitle: "BOLT 1 1, threat west 4, 10000, furball, merged with 1 friendly, Flanker.",
			speech:   "BOLT 1 1, Threat west 4, 10000, furball, merged with 1 friendly, Flanker.",
		},
		{
			name:     "range that rounds to 5 is close",
			group:    threatGroup{braa: braa(90, 5.4), track: brevity.West, declaration: brevity.Hostile, contacts: 1},
			subtitle: "BOLT 1 1, threat east 5, 10000, track west, hostile, Flanker.",
			speech:   "BOLT 1 1, Threat east 5, 10000, track west, hostile, Flanker.",
		},
		{
			name:     "range that rounds to 6 uses BRAA",
			group:    threatGroup{braa: braa(90, 5.6), track: brevity.West, declaration: brevity.Hostile, contacts: 1},
			subtitle: "BOLT 1 1, threat BRAA 090/6, 10000, hot, hostile, Flanker.",
			speech:   "BOLT 1 1, Threat bra 0 9 0, 6, 10000, hot, hostile, Flanker.",
		},
		{
			name: "threat to dispersed friendlies uses bullseye",
			group: threatGroup{
				bullseye:    brevity.NewBullseye(bearings.NewMagneticBearing(40*unit.Degree), 96*unit.NauticalMile),
				track:       brevity.South,
				declaration: brevity.Hostile,
				contacts:    1,
			},
			subtitle: "BOLT 1 1, threat bullseye 040/96, 10000, track south, hostile, Flanker.",
			speech:   "BOLT 1 1, Threat bullseye 0 4 0, 96, 10000, track south, hostile, Flanker.",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			c := &Composer{Callsign: "Anyface"}
			response := c.ComposeThreatCall(brevity.ThreatCall{Callsigns: []string{"bolt 1 1"}, Group: test.group})
			assert.Equal(t, test.subtitle, response.Subtitle)
			assert.Equal(t, test.speech, response.Speech)
		})
	}
}

func TestComposeCloseGroupResponses(t *testing.T) {
	t.Parallel()
	c := &Composer{Callsign: "Anyface"}
	group := threatGroup{
		braa: brevity.NewBRAA(
			bearings.NewMagneticBearing(2*unit.Degree),
			3*unit.NauticalMile,
			[]unit.Length{10000 * unit.Foot},
			brevity.Hot,
		),
		track:       brevity.South,
		declaration: brevity.Hostile,
		contacts:    1,
	}

	bogeyDope := c.ComposeBogeyDopeResponse(brevity.BogeyDopeResponse{Callsign: "bolt 1 1", Group: group})
	assert.Equal(t, "BOLT 1 1, threat north 3, 10000, track south, hostile, Flanker.", bogeyDope.Subtitle)
	assert.Equal(t, "BOLT 1 1, Threat north 3, 10000, track south, hostile, Flanker.", bogeyDope.Speech)

	snaplock := c.ComposeSnaplockResponse(brevity.SnaplockResponse{Callsign: "bolt 1 1", Declaration: brevity.Hostile, Group: group})
	assert.Equal(t, "BOLT 1 1, Threat north 3, 10000, track south, hostile, Flanker.", snaplock.Subtitle)
	assert.Equal(t, "BOLT 1 1, Threat north 3, 10000, track south, hostile, Flanker.", snaplock.Speech)
}
