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
docs/                ISSUES.md, protocol spec, threat model
scripts/             multi-node local demo
testdata/vectors/    crypto test vectors
```

The core interfaces are already committed so work can happen in parallel:
`transport.Transport`, `peer.Peer`, `protocol.Message`, `storage.Store`,
`gossip.Room`. Build against them, not against each other's internals.

## Contributing

1. Pick an open issue from [docs/ISSUES.md](docs/ISSUES.md) or the issue tracker. Check its *blocked by* list first.
2. Comment to get assigned, then branch from `main`.
3. `go vet ./... && go test -race ./...` must pass.
4. Open a PR referencing the issue. Merge needs green CI plus one maintainer review.

### Rules

- **No hand-rolled crypto.** Use `crypto/*` and `golang.org/x/crypto`. Design happens at the protocol level.
- Serialization that gets signed or hashed must be deterministic.
- Crypto PRs must pass the vectors in `testdata/vectors`.
- Tests, fuzzing and docs earn bonus points.

## Points

| Level  | Points | Label       |
|--------|--------|-------------|
| Easy   | 10     | `points-10` |
| Medium | 20-30  | `points-20` |
| Hard   | 40+    | `points-40` |

Topic labels: `good-first-issue`, `crypto`, `p2p`, `tui`, `protocol`, `testing`, `docs`.
