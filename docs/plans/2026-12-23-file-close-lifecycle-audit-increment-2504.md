# Increment 2504 — File.Close lifecycle audit

## Goal
Audit terminal close behavior, endpoint ownership, error aggregation, state release, and concurrency.

## Checklist
- [x] Verify output Flush precedes endpoint Close for writable access modes and is skipped for read-only files.
- [x] Verify Flush failure does not prevent the underlying Close attempt.
- [x] Verify Flush and Close errors are both retained with errors.Join/errors.Is identity.
- [x] Verify terminal cleanup releases reader, writer, closer, shared endpoint marker, pushback, deferred errors/EOF, token recovery, and unread state on success and failure.
- [x] Verify repeated and concurrent Close invoke endpoint operations at most once and subsequent Close is a nil no-op.
- [x] Verify one shared ReadWrite endpoint is closed once through the configured closer; distinct reader/writer endpoints are not implicitly closed separately.
- [x] Verify nil/typed-nil optional closer normalization and required endpoint validation.
- [x] Verify Close serializes with in-flight Read, Write, Flush, state queries, and concurrent Close.
- [x] Existing Object tests cover the reviewed lifecycle and error paths; no demonstrated production defect or justified missing regression test.
- [ ] Local Go runtime verification pending; GitHub repository interface has no local Go shell. Ignore CI.

## Findings
Close takes the File mutex for the full lifecycle. Writable files flush output before closing; read-only files skip writer Flush. Regardless of a Flush error, Close marks the File terminal and attempts the configured closer. Flush and closer errors are joined while preserving wrapped causes.

Cleanup releases both endpoints and all wrapper-owned read state even after endpoint failures. The first Close caches its error for CloseError; subsequent Close calls intentionally return nil without retrying Flush or Close. This is consistent across concurrent calls because the mutex serializes the terminal transition.

NewFile normalizes typed-nil optional closers to nil and rejects typed-nil required endpoints. A shared ReadWrite endpoint is flushed and closed once through the supplied closer; reader/writer interfaces are not separately closed.

Existing tests exercise success and failure cleanup, nested error identity, partial shared publication, idempotence, typed-nil handling, and serialization with Read/Write/Flush/Close and state queries. No demonstrated defect or grounded test gap was found; no production or test changes were made.

## Status
Static implementation/test audit complete. Runtime verification pending.
