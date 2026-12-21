# Increment 1631 — File input EOF auto-close contract

## Goal
Audit and lock down the PostScript file lifetime rule that an input file is implicitly closed when a file-reading operator encounters EOF.

## Scope
- VM input operators: `read`, `readstring`, `readhexstring`, `readline`, and file-form `token`.
- Immediate EOF behavior and host resource finalization.
- Preserve existing non-EOF error behavior: propagate the original error and do not implicitly close the file.

## Implementation
- Add one table-driven regression to `vm/vm_test.go`.
- Reuse the existing `vmCountingCloser` helper.
- Avoid creating operator-specific test files.

## Acceptance
- Every listed operator returns normally for immediate EOF.
- The PostScript file object reports closed after EOF.
- The host closer is invoked exactly once.
- Existing deferred non-EOF error and operand-stack atomicity tests continue to pass.
- Hosted CI is inspected and any failures are repaired; queued/cancelled runs are not reported as passing.

## Progress
- [x] Consolidated immediate-EOF lifecycle regression added.
- [ ] Local/hosted test and quality-gate validation.
- [ ] CI result reconciled for final commit.
