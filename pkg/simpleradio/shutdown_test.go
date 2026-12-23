package simpleradio

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/dharmab/skyeye/pkg/pcm/rate"
	"github.com/dharmab/skyeye/pkg/simpleradio/types"
	"github.com/dharmab/skyeye/pkg/simpleradio/voice"
	"github.com/stretchr/testify/require"
	"gopkg.in/hraban/opus.v2"
)

// shutdownTimeout is how long a goroutine may take to return after its context is canceled.
const shutdownTimeout = 250 * time.Millisecond

// requireStopsOnCancel runs f in a goroutine, waits for it to block, cancels the context passed to f, and checks that f
// returns within shutdownTimeout.
func requireStopsOnCancel(t *testing.T, blockFor time.Duration, f func(ctx context.Context)) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		f(ctx)
		close(done)
	}()
	time.Sleep(blockFor)
	cancel()
	select {
	case <-done:
	case <-time.After(shutdownTimeout):
		t.Fatalf("goroutine did not return within %v of context cancellation", shutdownTimeout)
	}
}

// newLoopbackUDP returns a UDP client connection dialed to a local UDP server.
func newLoopbackUDP(t *testing.T) (client, server *net.UDPConn) {
	t.Helper()
	server, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = server.Close() })
	client, err = net.DialUDP("udp", nil, server.LocalAddr().(*net.UDPAddr))
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })
	return client, server
}

func TestReceiveUDPStopsWhenVoiceChannelIsFull(t *testing.T) {
	t.Parallel()
	conn, server := newLoopbackUDP(t)
	c := &Client{udpConnection: conn}
	_, err := server.WriteToUDP(make([]byte, 100), conn.LocalAddr().(*net.UDPAddr))
	require.NoError(t, err)
	requireStopsOnCancel(t, 200*time.Millisecond, func(ctx context.Context) {
		c.receiveUDP(ctx, make(chan []byte), make(chan []byte))
	})
}

func TestReceiveUDPStopsWhenPingChannelIsFull(t *testing.T) {
	t.Parallel()
	conn, server := newLoopbackUDP(t)
	c := &Client{udpConnection: conn}
	_, err := server.WriteToUDP(make([]byte, types.GUIDLength), conn.LocalAddr().(*net.UDPAddr))
	require.NoError(t, err)
	requireStopsOnCancel(t, 200*time.Millisecond, func(ctx context.Context) {
		c.receiveUDP(ctx, make(chan []byte), make(chan []byte))
	})
}

func TestReceiveVoiceStopsWhenOutputIsFull(t *testing.T) {
	t.Parallel()
	packets := int(2 * minRxDuration / frameLength)
	r := &receiver{
		buffer:   make([]voice.Packet, packets),
		origin:   "origin0000000000000001",
		deadline: time.Now().Add(-time.Second),
	}
	c := &Client{receivers: map[types.Radio]*receiver{testRadio: r}}
	requireStopsOnCancel(t, 200*time.Millisecond, func(ctx context.Context) {
		c.receiveVoice(ctx, make(chan []byte), make(chan []voice.Packet))
	})
}

func TestDecodeVoiceStopsWhenReceiveIsNotRead(t *testing.T) {
	t.Parallel()
	encoder, err := opus.NewEncoder(int(rate.Wideband.Hertz()), channels, opusApplicationVoIP)
	require.NoError(t, err)
	frame, err := encodeFrame(encoder, make([]float32, frameSize))
	require.NoError(t, err)

	c := &Client{rxChan: make(chan Transmission), clients: make(map[types.GUID]types.ClientInfo)}
	in := make(chan []voice.Packet, 1)
	in <- []voice.Packet{{AudioBytes: frame, OriginGUID: []byte("origin0000000000000001")}}
	requireStopsOnCancel(t, 200*time.Millisecond, func(ctx context.Context) {
		c.decodeVoice(ctx, in)
	})
}

func TestEncodeVoiceStopsWhenTransmitterIsNotReading(t *testing.T) {
	t.Parallel()
	c := &Client{txChan: make(chan Transmission, 1), clientInfo: types.ClientInfo{GUID: testSelfGUID}}
	c.txChan <- Transmission{Audio: make([]float32, frameSize)}
	requireStopsOnCancel(t, 200*time.Millisecond, func(ctx context.Context) {
		c.encodeVoice(ctx, make(chan []voice.Packet))
	})
}

func TestReceiveTCPStopsWhileWaitingAfterReadError(t *testing.T) {
	t.Parallel()
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		// Accept and immediately close the connection, so the client's read fails with EOF.
		if conn, err := listener.Accept(); err == nil {
			_ = conn.Close()
		}
	}()
	conn, err := net.DialTCP("tcp", nil, listener.Addr().(*net.TCPAddr))
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	c := &Client{tcpConnection: conn}
	requireStopsOnCancel(t, 200*time.Millisecond, func(ctx context.Context) {
		c.receiveTCP(ctx)
	})
}

func TestReconnectStopsDuringBackoff(t *testing.T) {
	t.Parallel()
	// Reserve a local port, then close it so that connections to it are refused.
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	address := listener.Addr().String()
	// reconnect closes the existing connections before dialing new ones.
	tcpConn, err := net.DialTCP("tcp", nil, listener.Addr().(*net.TCPAddr))
	require.NoError(t, err)
	require.NoError(t, listener.Close())
	udpConn, _ := newLoopbackUDP(t)

	c := &Client{address: address, tcpConnection: tcpConn, udpConnection: udpConn}
	// After about 2.5 seconds of failed attempts, the backoff between attempts is longer than shutdownTimeout.
	requireStopsOnCancel(t, 2500*time.Millisecond, func(ctx context.Context) {
		_ = c.reconnect(ctx)
	})
}
