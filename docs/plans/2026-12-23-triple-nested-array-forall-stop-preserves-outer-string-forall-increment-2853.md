# Increment 2853 — Triple-nested Array Forall Stop preserves outer String Forall

## Goal
Verify that a Stop raised by the first element of the innermost Array Forall unwinds three nested Array Forall callback scopes without preventing the enclosing String Forall from processing its next character.

## Scope
- Reuse `vm/vm_test.go`; no new test file.
- Test-only regression unless a concrete production defect is demonstrated.
- Ignore CI.

## Coverage
- Outer String Forall iterates over two characters.
- Each character callback invokes three nested Array Forall levels.
- The innermost first element triggers Stop.
- Explicit `exec` invokes each nested procedure object.
- Assert exact operand stack contents, stopped result, continuation marker, execution stack cleanup, zeroed backing slots, and nil context execution stack.

## Acceptance
- [x] Regression added to existing `vm/vm_test.go`.
- [x] All nested procedure invocations are explicit.
- [x] Static review confirms unique test name and no production changes/new test files.
- [ ] Await user confirmation of full `go test ./... -count=1 -v -timeout 300s`; do not rerun preemptively.
- Status: implementation and static review complete; runtime verification pending (about 90%).


## Failure correction

- The first test version placed `stopped` after the nested loop in the callback instead of supplying the loop as its procedure operand; the VM correctly reported `stop is not inside stopped`.
- The callback now executes a dedicated `stoppedBody` procedure containing the triple-nested Array Forall, followed by the `stopped` operator. Each String Forall iteration therefore owns a valid Stop-catching scope.
- Production code remains unchanged. Await the user's next full-suite result; no test rerun performed here.
- Status: corrected test structure; runtime verification pending.


## Second failure correction

- The prior wrapper introduced an unnecessary extra procedure/exec layer around the outermost Array Forall. The established working pattern in this module passes the complete loop procedure directly as the operand to `stopped` (`outerArrayForall stopped`).
- The String Forall callback now places `outerArrayForall` immediately before `stopped`; the `stopped` operator owns and schedules the entire triple-nested loop. Explicit `exec` remains only at the inner callback boundaries where a procedure literal must be invoked to enter the next Forall.
- No production changes. Await user-provided full-suite verification; no test run performed.
- Status: corrected test structure; runtime verification pending.
