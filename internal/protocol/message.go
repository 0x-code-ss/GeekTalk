// Package protocol defines what goes on the wire: message types, framing
// (issue #12), the signed envelope (issue #10) and versioning (issue #16).
package protocol

import (
	"github.com/opencodeiiita/GeekTalk/internal/identity"
)

// Version is the wire protocol version sent in the handshake.
const Version uint16 = 1

// MaxFrameSize caps a single frame; decoders must reject anything larger.
const MaxFrameSize = 1 << 20

// MsgType identifies a frame's payload. Append only; never renumber.
type MsgType uint8

const (
	MsgUnknown MsgType = iota
	MsgHandshake
	MsgPing
	MsgPong
	MsgGetPeers
	MsgPeers
	MsgFindNode
	MsgNodes
	MsgDM
	MsgRoomJoin
	MsgRoomLeave
	MsgRoomMessage
	MsgGetHistory
	MsgHistory
	MsgFileChunk
)

// Message is anything that can be sent as a frame payload.
type Message interface {
	Type() MsgType
	// MarshalBinary must be deterministic: the same message always encodes to
	// the same bytes, because signatures and hashes are taken over them.
	MarshalBinary() ([]byte, error)
	UnmarshalBinary([]byte) error
}

// Envelope is a signed, end-to-end payload (issue #10). Room is empty for DMs.
// Prev links room messages into a hash chain (issue #29).
type Envelope struct {
	Sender    identity.Address
	Room      string
	Timestamp int64 // unix millis
	Prev      [][32]byte
	Payload   []byte // ciphertext once encryption lands
	Signature []byte // over every field above
}
