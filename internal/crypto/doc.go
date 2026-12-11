// Package crypto wraps the primitives GeekTalk uses. It never implements a
// primitive itself: use crypto/* and golang.org/x/crypto only.
//
//   - Sign / Verify, detached signatures ............ issue #7
//   - X25519 + HKDF (RFC 7748, RFC 5869) ............ issue #8
//   - ChaCha20-Poly1305 AEAD with nonce management .. issue #9
//   - Test vectors in testdata/vectors .............. issue #11
//   - Double Ratchet ................................ stretch
package crypto
