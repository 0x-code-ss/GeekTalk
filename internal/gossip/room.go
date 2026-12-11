// Package gossip implements room pub/sub (issue #26) and gossip propagation
// with a seen-message cache and TTL (issue #27).
package gossip

import (
	"github.com/opencodeiiita/GeekTalk/internal/identity"
	"github.com/opencodeiiita/GeekTalk/internal/protocol"
)

// Room is one chat topic shared across the network.
type Room interface {
	Name() string
	Members() []identity.Address
	// Publish signs, appends to the room chain and gossips env.
	Publish(env *protocol.Envelope) error
	// Messages delivers validated messages, in chain order, until Leave.
	Messages() <-chan *protocol.Envelope
	Leave() error
}
