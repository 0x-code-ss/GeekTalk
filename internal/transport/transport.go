// Package transport moves frames between nodes: TCP listener and dialer
// (issue #13), the Noise-XX-style handshake (issue #14) and the encrypted
// channel with replay protection (issue #15).
package transport

import (
	"context"
	"net"

	"github.com/opencodeiiita/GeekTalk/internal/identity"
	"github.com/opencodeiiita/GeekTalk/internal/protocol"
)

// Conn is an authenticated, encrypted connection to one remote node.
type Conn interface {
	RemoteID() identity.NodeID
	RemoteAddr() net.Addr
	Send(protocol.Message) error
	// Recv returns the next frame's type and raw payload.
	Recv() (protocol.MsgType, []byte, error)
	Close() error
}

// Transport accepts and opens Conns. Every Conn it returns has already
// completed the handshake.
type Transport interface {
	Listen(addr string) error
	Dial(ctx context.Context, addr string) (Conn, error)
	// Accept blocks until an inbound peer has finished the handshake.
	Accept() (Conn, error)
	Close() error
}
