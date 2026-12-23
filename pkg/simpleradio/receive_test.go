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

// TestReceiveVoicePublishedTransmissions checks how many transmissions receiveVoice publishes for a transmission sent
// on the given radios, when the client listens on testRadio, testOtherRadio and testThirdRadio.
func TestReceiveVoicePublishedTransmissions(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		radios   []types.Radio
		expected int
	}{
		{"several frequencies", []types.Radio{testThirdRadio, testOtherRadio, testRadio}, 1},
		{"one frequency", []types.Radio{testOtherRadio}, 1},
		{"other frequency", []types.Radio{{Frequency: 121_500_000, Modulation: types.ModulationAM}}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			c := &Client{receivers: map[types.Radio]*receiver{
				testRadio:      {},
				testOtherRadio: {},
				testThirdRadio: {},
			}}

			frequencies := make([]voice.Frequency, 0, len(test.radios))
			for _, radio := range test.radios {
				frequencies = append(frequencies, voice.Frequency{Frequency: radio.Frequency, Modulation: byte(radio.Modulation)})
			}
			// Send a transmission long enough to be published.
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
			assert.Len(t, out, test.expected)
		})
	}
}
