// Package storage persists messages, peers and rooms with bbolt (issue #33)
// and queues DMs for offline peers (issue #34).
package storage

import (
	"github.com/opencodeiiita/GeekTalk/internal/identity"
	"github.com/opencodeiiita/GeekTalk/internal/protocol"
)

// Store is the only thing that touches disk.
type Store interface {
	PutMessage(room string, hash [32]byte, env *protocol.Envelope) error
	GetMessage(room string, hash [32]byte) (*protocol.Envelope, error)
	// RoomHistory returns a room's messages in chain order.
	RoomHistory(room string) ([]*protocol.Envelope, error)

	PutPeer(id identity.NodeID, addr string) error
	Peers() (map[identity.NodeID]string, error)

	// Enqueue stores a DM for an unreachable peer; Drain hands them back once
	// the peer is online and removes them.
	Enqueue(to identity.Address, env *protocol.Envelope) error
	Drain(to identity.Address) ([]*protocol.Envelope, error)

	Close() error
}
