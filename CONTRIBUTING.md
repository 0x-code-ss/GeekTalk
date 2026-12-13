# Contributing to GeekTalk (OpenCode by GeekHaven, IIIT Allahabad)

Start with **Issue #0** (add yourself to `contributors/`). It checks that your Go setup works.

## Claim & PR Rules
1. **`first-come-first-serve`** (default): comment on the issue to claim it and wait for a maintainer to assign you. Issues may be unassigned if no progress or draft PR is posted within **48 hours**.
2. **`competitive`**: anyone may submit a PR before the posted deadline; the cleanest, best-tested PR earns the points.
3. **`open-for-all`**: submit directly without claiming.
4. **One issue per Pull Request.** Check the issue's *Blocked by* list before starting.
5. **Attach proof:** `go test -race ./...` output for every PR; a terminal recording or screenshot for CLI/TUI PRs.
6. Keep CI green before requesting review. Merge needs CI plus one maintainer review.

## Code Rules
- **No hand-rolled cryptography.** Use `crypto/*` and `golang.org/x/crypto` only; design happens at the protocol level.
- Anything that is signed or hashed must serialize deterministically.
- Build against the interfaces in `internal/` (`Transport`, `Peer`, `Message`, `Store`, `Room`), not other packages' internals.
- Never commit keystores, private keys or `.geektalk/` data.
- Run `gofmt -w .` and `go vet ./...` before pushing.

GeekTalk is educational and unaudited. Do not use it for real secrets.
