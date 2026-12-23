package simpleradio

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestClientReconnectsAfterServerClosesTCPConnection covers an SRS server restart. The restarted server closes the
// client's TCP connection but keeps answering UDP pings, so the client must reconnect because of the TCP error alone.
func TestClientReconnectsAfterServerClosesTCPConnection(t *testing.T) {
	t.Parallel()
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	accepted := make(chan *net.TCPConn, 2)
	go func() {
		for {
			conn, err := listener.AcceptTCP()
			if err != nil {
				return
			}
			accepted <- conn
		}
	}()

	tcpConn, err := net.DialTCP("tcp", nil, listener.Addr().(*net.TCPAddr))
	require.NoError(t, err)
	udpConn, _ := newLoopbackUDP(t)
	c := &Client{
		address:       listener.Addr().String(),
		tcpConnection: tcpConn,
		udpConnection: udpConn,
		lastPing:      time.Now(),
	}

	// The server resets the first connection, like an SRS server that restarted. A linger of zero makes Close send a
	// reset, so the client's next write fails, as it did in production with "An existing connection was forcibly
	// closed by the remote host."
	first := <-accepted
	require.NoError(t, first.SetLinger(0))
	require.NoError(t, first.Close())

	ctx, cancel := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	wg.Go(func() { c.receiveTCP(ctx) })
	wg.Go(func() { c.autoheal(ctx) })
	t.Cleanup(func() {
		cancel()
		wg.Wait()
		c.close()
	})

	select {
	case second := <-accepted:
		_ = second.Close()
	case <-time.After(2 * pingInterval):
		t.Fatal("client did not reconnect to the SRS server after the TCP connection was closed")
	}
}

// TestSendPingDuringReconnect checks that the client can send to the SRS server while autoheal replaces the
// connections. Run it with the race detector.
func TestSendPingDuringReconnect(t *testing.T) {
	t.Parallel()
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.AcceptTCP()
			if err != nil {
				return
			}
			_ = conn.Close()
		}
	}()

	tcpConn, err := net.DialTCP("tcp", nil, listener.Addr().(*net.TCPAddr))
	require.NoError(t, err)
	udpConn, _ := newLoopbackUDP(t)
	c := &Client{address: listener.Addr().String(), tcpConnection: tcpConn, udpConnection: udpConn}

	var wg sync.WaitGroup
	wg.Go(func() { _ = c.reconnect(t.Context()) })
	wg.Go(func() { _ = c.sendPing() })
	wg.Wait()
	c.close()
}

// TestClientReconnectsAfterUDPPingFails checks that the client reconnects when it cannot send a UDP ping, without
// waiting for UDP pings from the server to stop.
func TestClientReconnectsAfterUDPPingFails(t *testing.T) {
	t.Parallel()
	listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })

	accepted := make(chan *net.TCPConn, 2)
	go func() {
		for {
			conn, err := listener.AcceptTCP()
			if err != nil {
				return
			}
			accepted <- conn
		}
	}()

	tcpConn, err := net.DialTCP("tcp", nil, listener.Addr().(*net.TCPAddr))
	require.NoError(t, err)
	first := <-accepted
	t.Cleanup(func() { _ = first.Close() })
	udpConn, _ := newLoopbackUDP(t)
	require.NoError(t, udpConn.Close())
	c := &Client{
		address:       listener.Addr().String(),
		tcpConnection: tcpConn,
		udpConnection: udpConn,
		lastPing:      time.Now(),
	}

	ctx, cancel := context.WithCancel(t.Context())
	var wg sync.WaitGroup
	wg.Go(func() { c.autoheal(ctx) })
	t.Cleanup(func() {
		cancel()
		wg.Wait()
		c.close()
	})

	select {
	case second := <-accepted:
		_ = second.Close()
	case <-time.After(2 * pingInterval):
		t.Fatal("client did not reconnect to the SRS server after a UDP ping failed")
	}
}
