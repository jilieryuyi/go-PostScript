# Increment 2604 — Shared Flush pushback unread recovery

## Scope
Resolve the seven reported failures around invalid shared-endpoint Discard counts, pushback history, and partial Discard recovery.

## Findings and changes
1. `File.Read` unconditionally restored `canUnread` when delivering a queued pushback byte. That resurrected stale host-read history after a Discard had advanced the host reader or returned an impossible count. Preserve the validity bit instead; only a subsequent successful host Read establishes fresh history.
2. The invalid-count recovery test explicitly reads the published byte from the host and then pushes/consumes it before retrying Flush. The retry therefore sees Buffered=0 and correctly does not call Discard again. Update the expected Discard count from two to one.
3. The partial-Discard test initialized staged `bc` and then wrote another `bc` through File.Write, publishing `bcbc`. Remove the duplicate initial staged bytes so the fixture publishes `bc` once; Discard(1) then leaves `c` as intended.

## Acceptance
- [x] Preserve invalidated unread-history state across pushback delivery.
- [x] Keep retry Discard count consistent with Buffered=0 after explicit host read.
- [x] Make partial-discard fixture publish exactly one `bc` sequence.
- [x] Reuse `object/object_test.go`; no extra test file or fixture type.
- [ ] Run the seven reported failing cases and shared Flush regression group.
- [ ] Run `go test ./... -count=1 -v -timeout 10s`; ignore CI results as requested.

## Commits
- `3230a43a766dbcd59b850ebca79b7ff17263d4ff` — preserve unread invalidation on pushback delivery.
- `52240585df62a6157cf3b99bec550756e6bae096` — correct recovery assertions and fixture input.

## Status
Implementation and test corrections committed directly to `main`. Runtime verification remains pending because this GitHub file interface does not provide a local Go command runner.
