// Package identity owns keys, NodeIDs, human-readable addresses and the
// encrypted on-disk keystore. Issues #3, #4, #5, #6.
//
// The address format is shared with GeekChain so a chat identity can also be
// a wallet. Do not change it without coordinating with that repo.
package identity

import "crypto/ed25519"

// NodeID is the SHA-256 of an Ed25519 public key. It is the key used in the
// Kademlia routing table (XOR distance, issue #23).
type NodeID [32]byte

// Address is the human-readable, checksummed form of a NodeID (issue #4).
type Address string

// Identity is a local user: the long-term signing key plus derived IDs.
type Identity struct {
	Public  ed25519.PublicKey
	Private ed25519.PrivateKey
	ID      NodeID
	Addr    Address
}
