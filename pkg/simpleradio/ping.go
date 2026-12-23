package simpleradio

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dharmab/skyeye/pkg/simpleradio/types"
	"github.com/rs/zerolog/log"
)

// pingInterval is how often SRS pings should be sent.
const pingInterval = 15 * time.Second

// sendPing sends a single ping to the SRS server over both TCP and UDP. It returns an error if either ping fails.
func (c *Client) sendPing() error {
	var err error
	if tcpErr := c.Send(c.newMessage(types.MessagePing)); tcpErr != nil {
		err = errors.Join(err, fmt.Errorf("failed to send TCP ping: %w", tcpErr))
	}
	if _, udpErr := c.currentUDPConnection().Write([]byte(c.clientInfo.GUID)); udpErr != nil {
		err = errors.Join(err, fmt.Errorf("failed to send UDP ping: %w", udpErr))
	}
	return err
}

// receivePings listens for incoming UDP ping packets and logs them at DEBUG level.
func (c *Client) receivePings(ctx context.Context, in <-chan []byte) {
	for {
		select {
		case b := <-in:
			n := len(b)
			if n < types.GUIDLength {
				log.Debug().Int("bytes", n).Msg("received UDP ping smaller than expected")
			} else if n > types.GUIDLength {
				log.Debug().Int("bytes", n).Msg("received UDP ping larger than expected")
			} else {
				log.Trace().Str("GUID", string(b[0:types.GUIDLength])).Msg("received UDP ping")
				t := time.Now()
				func() {
					c.lastPingLock.Lock()
					defer c.lastPingLock.Unlock()
					c.lastPing = t
				}()
			}
		case <-ctx.Done():
			log.Info().Msg("stopping SRS ping receiver due to context cancellation")
			return
		}
	}
}
