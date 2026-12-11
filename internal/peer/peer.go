// Package peer tracks who we are connected to: the peer table (issue #17),
// keepalive (issue #18), discovery (issues #22-#25) and scoring (issue #36).
package peer

import (
	"time"

	"github.com/opencodeiiita/GeekTalk/internal/identity"
	"github.com/opencodeiiita/GeekTalk/internal/protocol"
)

// Peer is a connected remote node.
type Peer interface {
	ID() identity.NodeID
	Addr() string
	Inbound() bool
	Latency() time.Duration
	Send(protocol.Message) error
	Disconnect(reason string) error
}

// Table holds live peers and enforces inbound/outbound limits and bans.
type Table interface {
	Add(Peer) error
	Remove(id identity.NodeID)
	Ban(id identity.NodeID, d time.Duration)
	Get(id identity.NodeID) (Peer, bool)
	All() []Peer
}
