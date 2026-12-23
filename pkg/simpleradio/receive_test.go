package simpleradio

import (
	"testing"
	"time"

	"github.com/dharmab/skyeye/pkg/simpleradio/types"
	"github.com/dharmab/skyeye/pkg/simpleradio/voice"
	"github.com/stretchr/testify/assert"
)

const testOriginGUID = "OriginGUID000000000000"

var testThirdRadio = types.Radio{Frequency: 30_000_000, Modulation: types.ModulationFM}

// receiveTestTransmission runs receiveVoice on a client listening on testRadio, testOtherRadio and testThirdRadio,
// feeds it a transmission long enough to be published, sent on the given radios, and returns the number of
// transmissions receiveVoice publishes.
func receiveTestTransmission(t *testing.T, radios ...types.Radio) int {
	t.Helper()
	c := &Client{receivers: map[types.Radio]*receiver{
		testRadio:      {},
		testOtherRadio: {},
		testThirdRadio: {},
	}}

	frequencies := make([]voice.Frequency, 0, len(radios))
	for _, radio := range radios {
		frequencies = append(frequencies, voice.Frequency{Frequency: radio.Frequency, Modulation: byte(radio.Modulation)})
	}
	packets := int(2 * minRxDuration / frameLength)
	in := make(chan []byte, packets)
	for id := 1; id <= packets; id++ {
		packet := voice.NewPacket([]byte{0}, frequencies, 1, uint64(id), 0, []byte(testOriginGUID), []byte(testOriginGUID))
		in <- packet.Encode()
	}

	out := make(chan []voice.Packet, len(c.receivers))
	go c.receiveVoice(t.Context(), in, out)

	// Wait for the end of the transmission to be detected and every receiver to be flushed.
	time.Sleep(maxRxGap + 500*time.Millisecond)
	return len(out)
}

func TestReceiveVoiceOnSeveralFrequenciesPublishesOnce(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 1, receiveTestTransmission(t, testThirdRadio, testOtherRadio, testRadio))
}

func TestReceiveVoiceOnOneFrequencyPublishesOnce(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 1, receiveTestTransmission(t, testOtherRadio))
}

func TestReceiveVoiceOnOtherFrequencyPublishesNothing(t *testing.T) {
	t.Parallel()
	assert.Equal(t, 0, receiveTestTransmission(t, types.Radio{Frequency: 121_500_000, Modulation: types.ModulationAM}))
}
