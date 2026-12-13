# GeekTalk

A decentralized, end-to-end encrypted terminal chat written in Go.
Part of **OPENCODE-2026**, Blockchain Wing, Geekhaven IIIT Allahabad.

Every user is a node. Identities are Ed25519 keypairs, messages are signed and
encrypted end to end, and each room's history is a hash-linked chain, so any
tampering can be detected. There is no central server.

> **Educational and unaudited.** Do not use GeekTalk for real secrets.

```
geektalk identity new
geektalk start --port 4001 --bootstrap 10.0.0.5:4000
geektalk chat --room general          # opens the TUI
geektalk dm <address> "hello"
geektalk peers
geektalk history --room general --verify
```

## Layout

```
cmd/geektalk/        entry point (cobra commands: issue #1)
internal/
  identity/          keys, NodeID, addresses, keystore
  crypto/            ECDH, AEAD, signatures, ratchet (wrappers only)
  protocol/          message types, framing, envelope, versioning
  transport/         TCP, handshake, secure channel
  peer/              peer table, scoring, discovery
  gossip/            room pub/sub, dedup, propagation
  chain/             per-room hash-linked message log
  storage/           bbolt persistence, offline queue
  tui/               bubbletea UI
  api/               local control socket
contributors/        one <roll_number>.txt per contributor (Issue #0)
docs/                ISSUES.md, protocol spec, threat model
scripts/             multi-node local demo
testdata/vectors/    crypto test vectors
```

The core interfaces are already committed so work can happen in parallel:
`transport.Transport`, `peer.Peer`, `protocol.Message`, `storage.Store`,
`gossip.Room`. Build against them, not against each other's internals.

## Contributing

Start with **Issue #0**, then read [CONTRIBUTING.md](CONTRIBUTING.md) for claim rules and code rules.
The full issue plan is in [docs/ISSUES.md](docs/ISSUES.md).

| Level  | Points |
|--------|--------|
| Easy   | 10     |
| Medium | 20-30  |
| Hard   | 40+    |
