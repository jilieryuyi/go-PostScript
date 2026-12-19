# Increment 908 — BOS declared-size/source-span consistency

Date: 2026-12-19
Branch: main
Module: parser

## Goal
Ensure a populated BOS TotalSize agrees with the positioned lexer token span, including the one-byte binary introducer, while retaining compatibility for synthetic tokens without source positions.

## Scope
- Extend BOS metadata validation to receive the source token span.
- When TotalSize is populated and either endpoint has source metadata, require End.Offset - Start.Offset == TotalSize + 1.
- Keep offset arithmetic overflow-safe and rely on the existing source-order preflight for ordered, non-negative spans.
- Keep zero-position synthetic tokens compatible.
- Add grouped parser tests for undersized/oversized declared span, valid span, and synthetic span.
- Update incremental plan and DEVELOPMENT_STATUS.md.

## Acceptance
- [x] Plan archived before implementation.
- [x] Source-span consistency implemented with overflow-safe arithmetic; the span includes the one-byte BOS introducer.
- [x] Regressions grouped in parser/parser_test.go for shorter, longer, and exact spans.
- [ ] Go formatting/tests/race status recorded without claiming unavailable checks.
- [ ] CI lookup recorded; CI infrastructure failures do not block progress.

## Completion
- Production implementation: committed (`3a096b8`).
- Regression source: committed (`f4b92f5`).
- Runtime validation: pending.
