# Increment 4964 — rasterize leading standalone combining marks

## Problem

A supported zero-advance combining glyph at the beginning of a `show` string has no preceding advancing glyph. The previous raster overlay path therefore received a zero anchor advance and returned without painting. This left a leading acute/diaeresis/etc. invisible even when an advancing base glyph followed immediately.

## Change

- During `State.Show`, retain the existing previous-glyph anchor whenever one exists.
- When a supported combining mark has no previous advancing glyph, scan forward to the first mapped glyph with a positive AFM advance and use that glyph's origin and advance as the raster anchor.
- Keep the mark's own advance at zero and retain the original glyph event/byte. No synthetic Unicode base or invented text advance is introduced.
- Add `TestRasterLeadingCombiningMarkAnchorsToFollowingGlyph`, comparing leading U+0301 + `AB` against plain `AB`. It requires visible raster ink and identical final text position.

## Validation

- Parent revision `73d0813d5d91d0d12ce4896949142419bf628ac7`: user reports `go test ./... -json -timeout=300s` passed.
- Increment 4964 source and regression test are committed after that report. The new test and full suite have **not** been executed on the Increment 4964 commits in this session.
- Run `gofmt -w graphics/state.go graphics/state_test.go`, `go test ./graphics -run 'TestRaster(LeadingCombiningMarkAnchorsToFollowingGlyph|StandaloneCombiningMarks.*)' -count=1`, `go test ./... -json -timeout=300s`, and `go vet ./...` on the current `main` HEAD before marking this increment validated.

## Scope

This is a raster-only fallback for a leading combining mark followed by an advancing glyph. A string containing only combining marks still has no base glyph to anchor to and remains a separate typography decision. It does not change SVG/PDF text events or general shaping behavior.
