package radar

import (
	"testing"
	"time"

	"github.com/dharmab/skyeye/pkg/callsigns"
	"github.com/dharmab/skyeye/pkg/coalitions"
	"github.com/dharmab/skyeye/pkg/trackfiles"
	"github.com/martinlindhe/unit"
	"github.com/paulmach/orb"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetByCallsign(t *testing.T) {
	t.Parallel()
	db := newContactDatabase()
	trackfile := trackfiles.New(trackfiles.Labels{
		ID:        1,
		Name:      "Mobius 1 Reaper",
		Coalition: coalitions.Blue,
		ACMIName:  "F-15C",
	})
	db.set(trackfile)

	name, tf, ok := db.getByCallsignAndCoalititon("mobius 1", coalitions.Blue)
	require.True(t, ok)
	assert.Equal(t, "mobius 1", name)
	assert.Equal(t, trackfile, tf)

	_, _, ok = db.getByCallsignAndCoalititon("mobius 1", coalitions.Red)
	require.False(t, ok)

	name, tf, ok = db.getByCallsignAndCoalititon("moebius 1", coalitions.Blue)
	require.True(t, ok)
	assert.Equal(t, "mobius 1", name)
	assert.Equal(t, trackfile, tf)

	_, _, ok = db.getByCallsignAndCoalititon("yellow 13", coalitions.Red)
	assert.False(t, ok)
}

func TestRealCallsigns(t *testing.T) {
	t.Parallel()
	// Callsigns collected from Discord
	testCases := []struct {
		Name    string
		heardAs string
	}{
		{Name: "Hussein 1-1 | SpyderF16", heardAs: "houston 1 1"},
		{Name: "Witch 1-1", heardAs: "which 1 1"},
		{Name: "Spare 15", heardAs: "spear 15"},
		{Name: "Olympus-1-1", heardAs: "olympus 1 1"},
	}
	db := newContactDatabase()

	for i, test := range testCases {
		trackfile := trackfiles.New(trackfiles.Labels{
			ID:        uint64(i), //nolint:gosec // i is never negative
			Name:      test.Name,
			Coalition: coalitions.Blue,
			ACMIName:  "F-15C",
		})
		db.set(trackfile)
	}

	for i, test := range testCases {
		parsedCallsign, ok := callsigns.ParsePilotCallsign(test.Name)
		require.True(t, ok)
		foundCallsign, tf, ok := db.getByCallsignAndCoalititon(test.heardAs, coalitions.Blue)
		require.True(t, ok, "queried %s, expected %s, but result was %v", test.heardAs, test.Name, ok)
		assert.Equal(t, parsedCallsign, foundCallsign)
		assert.Equal(t, uint64(i), tf.Contact.ID) //nolint:gosec // i is never negative
	}
}

func TestClanTagCollision(t *testing.T) {
	t.Parallel()
	db := newContactDatabase()

	tf1 := trackfiles.New(trackfiles.Labels{
		ID:        1,
		Name:      "[ABC]Viper 1-1",
		Coalition: coalitions.Blue,
		ACMIName:  "F-16C",
	})
	tf2 := trackfiles.New(trackfiles.Labels{
		ID:        2,
		Name:      "[XYZ]Viper 1-1",
		Coalition: coalitions.Blue,
		ACMIName:  "F-16C",
	})
	db.set(tf1)
	db.set(tf2)

	_, ok := db.getByID(1)
	assert.True(t, ok, "first contact should still be reachable by ID after second contact with same normalized callsign is added")

	_, ok = db.getByID(2)
	assert.True(t, ok, "second contact should be reachable by ID")
}

func TestDeleteCleansIndex(t *testing.T) {
	t.Parallel()
	db := newContactDatabase()

	tf := trackfiles.New(trackfiles.Labels{
		ID:        1,
		Name:      "[CLAN]Mobius 1-1",
		Coalition: coalitions.Blue,
		ACMIName:  "F-15C",
	})
	db.set(tf)

	_, _, ok := db.getByCallsignAndCoalititon("mobius 1 1", coalitions.Blue)
	require.True(t, ok)

	db.delete(1)

	_, _, ok = db.getByCallsignAndCoalititon("mobius 1 1", coalitions.Blue)
	assert.False(t, ok, "deleted contact should not be findable by callsign")
}

func TestDeleteKeepsIndexOfRespawnedContact(t *testing.T) {
	t.Parallel()
	db := newContactDatabase()

	// A player leaves their aircraft and respawns under the same name before the
	// old aircraft's trackfile is deleted.
	oldAircraft := trackfiles.New(trackfiles.Labels{
		ID:        1,
		Name:      "Eagle 11 | Cooper",
		Coalition: coalitions.Blue,
		ACMIName:  "FA-18C_hornet",
	})
	newAircraft := trackfiles.New(trackfiles.Labels{
		ID:        2,
		Name:      "Eagle 11 | Cooper",
		Coalition: coalitions.Blue,
		ACMIName:  "FA-18C_hornet",
	})
	db.set(oldAircraft)
	db.set(newAircraft)

	db.delete(1)

	_, tf, ok := db.getByCallsignAndCoalititon("eagle 1 1", coalitions.Blue)
	require.True(t, ok, "respawned contact should be findable by callsign after the old contact is deleted")
	assert.Equal(t, uint64(2), tf.Contact.ID)

	db.delete(2)

	_, _, ok = db.getByCallsignAndCoalititon("eagle 1 1", coalitions.Blue)
	assert.False(t, ok, "deleted contact should not be findable by callsign")
}

func TestGetByID(t *testing.T) {
	t.Parallel()
	db := newContactDatabase()
	trackfile := trackfiles.New(trackfiles.Labels{
		ID:        1,
		Name:      "Mobius 1 Reaper",
		Coalition: coalitions.Blue,
		ACMIName:  "F-15C",
	})
	db.set(trackfile)

	val, ok := db.getByID(1)
	require.True(t, ok)
	assert.Equal(t, trackfile, val)

	_, ok = db.getByID(2)
	assert.False(t, ok)
}

func TestSet(t *testing.T) {
	t.Parallel()
	database := newContactDatabase()
	trackfile := trackfiles.New(trackfiles.Labels{
		ID:        1,
		Name:      "Mobius 1 Reaper",
		Coalition: coalitions.Blue,
		ACMIName:  "F-15C",
	})
	database.set(trackfile)

	val, ok := database.getByID(1)
	require.True(t, ok)
	assert.Equal(t, trackfile, val)

	trackfile.Update(trackfiles.Frame{
		Time: time.Now(),
		Point: orb.Point{
			1,
			1,
		},
		Altitude: 1000 * unit.Foot,
		Heading:  90 * unit.Degree,
	})

	database.set(trackfile)

	val, ok = database.getByID(1)
	require.True(t, ok)
	assert.Equal(t, trackfile, val)
}

func TestDelete(t *testing.T) {
	t.Parallel()
	database := newContactDatabase()
	trackfile := trackfiles.New(trackfiles.Labels{
		ID:        1,
		Name:      "Mobius 1 Reaper",
		Coalition: coalitions.Blue,
		ACMIName:  "F-15C",
	})
	database.set(trackfile)

	_, ok := database.getByID(1)
	assert.True(t, ok)

	ok = database.delete(1)
	require.True(t, ok)

	_, ok = database.getByID(1)
	assert.False(t, ok)

	ok = database.delete(2)
	require.False(t, ok)
}

func TestClear(t *testing.T) {
	t.Parallel()
	database := newContactDatabase()
	trackfile := trackfiles.New(trackfiles.Labels{
		ID:        1,
		Name:      "Mobius 1 Reaper",
		Coalition: coalitions.Blue,
		ACMIName:  "F-15C",
	})
	database.set(trackfile)

	trackfile, ok := database.getByID(1)
	require.True(t, ok)
	assert.Equal(t, "Mobius 1 Reaper", trackfile.Contact.Name)

	database.reset()

	trackfile = trackfiles.New(trackfiles.Labels{
		ID:        2,
		Name:      "Yellow 13 Reiher",
		Coalition: coalitions.Red,
		ACMIName:  "Su-27",
	})
	database.set(trackfile)

	_, ok = database.getByID(1)
	require.False(t, ok)
	trackfile, ok = database.getByID(2)
	require.True(t, ok)
	assert.Equal(t, "Yellow 13 Reiher", trackfile.Contact.Name)
}

func TestValues(t *testing.T) {
	t.Parallel()
	db := newContactDatabase()

	mobius := trackfiles.New(trackfiles.Labels{
		ID:        1,
		Name:      "Mobius 1 Reaper",
		Coalition: coalitions.Blue,
		ACMIName:  "F-15C",
	})
	db.set(mobius)

	yellow := trackfiles.New(trackfiles.Labels{
		ID:        2,
		Name:      "Yellow 13 Reiher",
		Coalition: coalitions.Red,
		ACMIName:  "Su-27",
	})
	db.set(yellow)

	foundMobius := false
	foundYellow := false
	for trackfile := range db.values() {
		switch trackfile.Contact.ID {
		case mobius.Contact.ID:
			require.Equal(t, mobius, trackfile)
			foundMobius = true
		case yellow.Contact.ID:
			require.Equal(t, yellow, trackfile)
			foundYellow = true
		}
		if foundMobius && foundYellow {
			break
		}
	}
	assert.True(t, foundMobius)
	assert.True(t, foundYellow)
}
