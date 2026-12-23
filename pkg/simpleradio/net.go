package simpleradio

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"time"

	"github.com/dharmab/skyeye/pkg/simpleradio/types"
	"github.com/rs/zerolog/log"
)

// connectTCP connects to the SRS server over TCP.
func (c *Client) connectTCP() error {
	log.Info().Str("address", c.address).Msg("connecting to SRS server TCP socket")
	tcpAddress, err := net.ResolveTCPAddr("tcp", c.address)
	if err != nil {
		return fmt.Errorf("failed to resolve SRS server address %v: %w", c.address, err)
	}
	connection, err := net.DialTCP("tcp", nil, tcpAddress)
	if err != nil {
		return fmt.Errorf("failed to connect to data socket: %w", err)
	}
	c.tcpConnection = connection
	return nil
}

// connectUDP connects to the SRS server over UDP.
func (c *Client) connectUDP() error {
	log.Info().Str("address", c.address).Msg("connecting to SRS server UDP socket")
	udpAddress, err := net.ResolveUDPAddr("udp", c.address)
	if err != nil {
		return fmt.Errorf("failed to resolve SRS server address %v: %w", c.address, err)
	}
	connection, err := net.DialUDP("udp", nil, udpAddress)
	if err != nil {
		return fmt.Errorf("failed to connect to UDP socket: %w", err)
	}
	c.udpConnection = connection
	return nil
}

// reconnect closes the existing connections and attempts to reconnect to the
// SRS server. It will retry until successful or the context is canceled.
func (c *Client) reconnect(ctx context.Context) error {
	var err error
	backoff := frameLength

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			log.Info().Msg("attempting to reconnect to SRS server")
			_ = c.tcpConnection.Close()
			err = c.connectTCP()
			if err == nil {
				log.Info().Msg("successfully reconnected to SRS server over TCP")
				_ = c.udpConnection.Close()
				err = c.connectUDP()
				if err == nil {
					log.Info().Msg("successfully reconnected to SRS server over UDP")
					return nil
				}
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
			backoff = min(time.Duration(float64(backoff)*math.Sqrt2), time.Minute)

			log.Error().Err(err).Stringer("retryIn", backoff).Msg("failed to reconnect to SRS server, retrying")
		}
	}
}

// receiveUDP listens for incoming UDP packets and routes them to the appropriate channel.
func (c *Client) receiveUDP(ctx context.Context, pingChan chan<- []byte, voiceChan chan<- []byte) {
	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("stopping SRS packet receiver due to context cancellation")
			return
		default:
			buf := make([]byte, 1500)
			n, err := c.udpConnection.Read(buf)
			switch {
			case errors.Is(err, net.ErrClosed):
				if ctx.Err() == nil {
					log.Error().Err(err).Msg("UDP connection closed")
					time.Sleep(5 * time.Millisecond)
				}
			case errors.Is(err, io.EOF):
				log.Error().Err(err).Msg("UDP connection returned EOF")
			case err != nil:
				log.Error().Err(err).Msg("UDP connection read error")
			case n == 0:
				log.Warn().Err(err).Msg("0 bytes read from UDP connection")
			default:
				packet := make([]byte, n)
				copy(packet, buf)
				switch {
				case n < types.GUIDLength:
					log.Debug().Int("bytes", n).Msg("UDP packet smaller than expected")
				case n == types.GUIDLength:
					// Ping packet
					select {
					case pingChan <- packet:
					case <-ctx.Done():
						return
					}
				case n > types.GUIDLength:
					// Voice packet
					select {
					case voiceChan <- packet:
					case <-ctx.Done():
						return
					}
				}
			}
		}
	}
}

// receiveTCP listens for incoming TCP messages and routes them to the appropriate handler.
func (c *Client) receiveTCP(ctx context.Context) {
	// autoheal replaces c.tcpConnection while holding lastPingLock.
	c.lastPingLock.RLock()
	connection := c.tcpConnection
	c.lastPingLock.RUnlock()
	reader := bufio.NewReader(connection)
	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("stopping SRS client due to context cancellation")
			return
		default:
			line, err := reader.ReadBytes(byte('\n'))
			if err != nil {
				if errors.Is(err, net.ErrClosed) && ctx.Err() != nil {
					continue
				}
				log.Error().Err(err).Msg("error reading from SRS server TCP socket")
				// Wait before reconnecting, so that a server which accepts and then closes each connection does not
				// cause a busy loop.
				select {
				case <-ctx.Done():
					return
				case <-time.After(pingInterval):
				}
				// autoheal does not notice a broken TCP connection by itself, because a restarted SRS server closes
				// the connection but keeps answering UDP pings.
				func() {
					c.lastPingLock.Lock()
					defer c.lastPingLock.Unlock()
					autohealReplacedConnection := c.tcpConnection != connection
					if !autohealReplacedConnection {
						c.heal(ctx)
					}
					connection = c.tcpConnection
				}()
				reader = bufio.NewReader(connection)
				continue
			}

			var message types.Message
			jsonErr := json.Unmarshal(line, &message)
			if jsonErr != nil {
				log.Warn().Str("text", string(line)).Err(jsonErr).Msg("failed to unmarshal message")
			} else {
				c.handleMessage(message)
			}
		}
	}
}
