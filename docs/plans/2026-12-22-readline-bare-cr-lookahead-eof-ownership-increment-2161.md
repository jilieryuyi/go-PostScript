# Increment 2161 — Keep incidental readline CR-lookahead EOF non-owning

## Problem
A bare-CR line terminator requires one lookahead read to distinguish CR from CRLF. EOF from that lookahead is incidental: readline has already found a complete line terminator and does not return an EOF result to its caller. Closing the caller-owned file at this point prevents a subsequent readstring/readhexstring from observing the stable EOF state and violates the expected open-file ownership boundary.

## Changes
- Added `readStreamByteWithEOFPolicy`; the normal stream helper keeps automatic EOF-close behavior, while readline's CR lookahead opts out.
- A subsequent reader observes the already-recorded EOF. readstring/readhexstring leave the file open; explicit Close remains the caller's responsibility.
- Updated grouped readline EOF lifecycle tests to assert open / zero closes after bare-CR lookahead and after string-reader EOF, then explicit Close once.
- Updated the token/bytesavailable/read regression to use the existing one-byte chunking wrapper over strings.Reader. This isolates the deferred EOF boundary (data bytes returned without EOF, EOF on the following read) from the shared data-plus-error helper, whose dedicated tests continue covering data+error delivery.

## Acceptance
- [x] Incidental EOF during bare-CR lookahead does not close the file.
- [x] Normal read/readline EOF paths retain automatic close behavior when EOF is the operator result.
- [x] readstring/readhexstring observe EOF without closing the caller-owned file.
- [x] Token consumes the complete token and whitespace terminator before deferred EOF is observed by read.
- [x] Tests remain grouped in vm/vm_test.go.
- [ ] Run focused and full Go tests on synchronized main; CI ignored.

## Status
Implementation and regression expectation updates committed directly to main. Runtime validation pending.
