# GeekTalk issue list

46 issues in 4 phases. Release Phase 3 around the end of Week 1 and Phase 4 around the end of Week 2.
**Critical path:** #14 handshake, #27 gossip, #29 hash-linked log, #31 history sync. Give these to your strongest contributors or split them.

Each issue is posted with `.github/ISSUE_TEMPLATE/opencode_task.md`.

**Labels (org-wide):** `Points: 10` (Easy), `Points: 20`/`Points: 30` (Medium), `Points: 40`/`Points: 50` (Hard); `good first issue` on Easy ones; `open-for-all` or `competitive` when the claim rule isn't the default first-come-first-serve. Track goes in the issue's Tags line, not a label.

"Blocked by" uses the issue numbers below; remap to GitHub numbers when posting.

## Phase 1: Identity and cryptography (Week 1)

| #  | Level  | Pts   | Issue | Files | Blocked by | Track |
|----|--------|-------|-------|-------|------------|--------|
| 1  | Easy   | 10    | CLI skeleton with cobra, config file, logging | `cmd/` | none | cli |
| 2  | Easy   | 10    | CI pipeline: lint, test, build, race detector (extend `ci.yml`) | `.github/` | none | testing |
| 3  | Medium | 20-30 | Ed25519 keypair generation and NodeID type | `identity/` | none | crypto |
| 4  | Medium | 20-30 | Human-readable address (hash of pubkey + checksum, Base58 or Bech32). Must match GeekChain | `identity/` | 3 | crypto |
| 5  | Medium | 20-30 | Encrypted keystore (argon2/scrypt + AES-GCM) | `identity/` | 3 | crypto |
| 6  | Easy   | 10    | `identity new`, `identity show`, `identity export/import` | `cmd/` | 1, 4, 5 | cli |
| 7  | Medium | 20-30 | Sign/verify helpers with a detached-signature format | `crypto/` | 3 | crypto |
| 8  | Medium | 20-30 | X25519 key exchange + HKDF (RFC 7748, RFC 5869) | `crypto/` | none | crypto |
| 9  | Medium | 20-30 | AEAD wrapper (ChaCha20-Poly1305) with nonce management | `crypto/` | none | crypto |
| 10 | Medium | 20-30 | Envelope: sender, timestamp, payload, signature, deterministic serialization | `protocol/` | 4, 7 | protocol |
| 11 | Easy   | 10    | Unit tests and test vectors for all crypto helpers | `crypto/`, `testdata/vectors/` | 7, 8, 9 | testing, crypto |

## Phase 2: Wire protocol and secure transport (Week 2)

| #  | Level  | Pts   | Issue | Files | Blocked by | Track |
|----|--------|-------|-------|-------|------------|--------|
| 12 | Medium | 20-30 | Length-prefixed framing with message-type enum, enforce `MaxFrameSize` | `protocol/` | none | protocol |
| 13 | Medium | 20-30 | TCP listener, dialer, connection manager | `transport/` | 12 | p2p |
| 14 | Hard   | 40+   | Authenticated handshake: ephemeral key exchange + signed identity proof (Noise XX style) | `transport/` | 7, 8, 13 | p2p, crypto |
| 15 | Medium | 20-30 | Secure channel: encrypted frames, per-direction counters, replay protection | `transport/` | 9, 14 | p2p, crypto |
| 16 | Medium | 20-30 | Protocol versioning and capability negotiation | `protocol/`, `transport/` | 14 | protocol |
| 17 | Medium | 20-30 | Peer table: inbound/outbound limits, add, remove, ban | `peer/` | 13 | p2p |
| 18 | Easy   | 10    | Ping/pong keepalive and latency | `peer/` | 15, 17 | p2p |
| 19 | Medium | 20-30 | Graceful disconnect, reconnect with backoff, timeouts | `transport/`, `peer/` | 17 | p2p |
| 20 | Easy   | 10    | `geektalk start` and `geektalk peers` | `cmd/` | 1, 17 | cli |
| 21 | Medium | 20-30 | Direct messages over the secure channel (`dm` command) | `cmd/`, `protocol/` | 10, 15, 20 | p2p, cli |

## Phase 3: Decentralized messaging (Week 3)

| #  | Level  | Pts   | Issue | Files | Blocked by | Track |
|----|--------|-------|-------|-------|------------|--------|
| 22 | Medium | 20-30 | Bootstrap node list, GetPeers/Peers exchange | `peer/` | 17 | p2p |
| 23 | Hard   | 40+   | Kademlia-style routing table (XOR distance, k-buckets) | `peer/` | 3 | p2p |
| 24 | Medium | 20-30 | Iterative node lookup using the routing table | `peer/` | 22, 23 | p2p |
| 25 | Medium | 20-30 | mDNS or UDP broadcast LAN discovery | `peer/` | 17 | p2p |
| 26 | Hard   | 40+   | Room pub/sub: join, leave, topic subscription tracking | `gossip/` | 15, 17 | p2p |
| 27 | Hard   | 40+   | Gossip propagation with seen-message cache (no loops, TTL) | `gossip/` | 26 | p2p |
| 28 | Medium | 20-30 | Validation pipeline: signature, timestamp window, size limits | `gossip/`, `protocol/` | 10 | protocol |
| 29 | Hard   | 40+   | Per-room hash-linked log (messages reference previous hashes) | `chain/` | 10 | protocol |
| 30 | Medium | 20-30 | Merkle root over room history + `history --verify` | `chain/`, `cmd/` | 29 | crypto, cli |
| 31 | Hard   | 40+   | History sync: new peer fetches missing messages and verifies the chain | `chain/`, `gossip/` | 27, 29, 33 | p2p |
| 32 | Medium | 20-30 | Fork/conflict handling for concurrent appends (deterministic ordering) | `chain/` | 29 | protocol |
| 33 | Medium | 20-30 | Persistent storage with bbolt (messages, peers, rooms) | `storage/` | 10 | core |
| 34 | Medium | 20-30 | Offline store-and-forward queue for DMs | `storage/` | 21, 33 | p2p |

## Phase 4: Privacy, UX and hardening (Week 4)

| #  | Level  | Pts   | Issue | Files | Blocked by | Track |
|----|--------|-------|-------|-------|------------|--------|
| 35 | Hard   | 40+   | Group encryption: shared room key, rotation on membership change | `crypto/`, `gossip/` | 26, 37 | crypto |
| 36 | Medium | 20-30 | Peer reputation scoring and rate limiting | `peer/` | 17, 28 | p2p |
| 37 | Medium | 20-30 | Invite links and signed room-membership list | `gossip/`, `cmd/` | 7, 26 | crypto |
| 38 | Medium | 20-30 | bubbletea TUI: message view, input box, room list | `tui/` | 26, 41 | tui |
| 39 | Medium | 20-30 | TUI: peer sidebar, connection status, delivery indicators | `tui/` | 38 | tui |
| 40 | Medium | 20-30 | Chunked file transfer with hash verification | `protocol/`, `cmd/` | 21 | p2p |
| 41 | Medium | 20-30 | Local control API (unix socket) for CLI and TUI | `api/` | 20 | cli |
| 42 | Hard   | 40+   | `geektalk demo --nodes 5` with simulated latency and packet loss | `cmd/`, `scripts/` | 27 | testing |
| 43 | Hard   | 40+   | Integration test: N nodes chat, one drops, rejoins, converges | tests | 31, 42 | testing |
| 44 | Medium | 20-30 | Fuzz tests for frame decoder and message parser | `protocol/` | 10, 12 | testing |
| 45 | Medium | 20-30 | Metrics, or `geektalk netmap` printing the peer graph | `cmd/`, `peer/` | 22 | cli |
| 46 | Easy   | 10    | Docs: protocol spec, threat model, demo walkthrough | `docs/` | 14, 27 | docs |

## Stretch

- Double Ratchet for forward-secret DMs
- NAT traversal: STUN-style discovery and hole punching
- Swap transport for go-libp2p
- Anchor a room's Merkle root to GeekChain
- Tor / SOCKS5 proxy support
- Reactions, edits, signed deletions
