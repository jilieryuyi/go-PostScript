# Increment 214 — Parser adjacent slice-region boundaries

## Goal

Assert that distinct slice views whose full-capacity ranges are exactly adjacent are cloned into independent regions rather than accidentally treated as overlapping aliases.

## Scope

- Add one focused test to the existing `parser/parser_test.go`.
- Cover both `[]any` and `[]byte`.
- Build adjacent, non-overlapping full-capacity views over one caller-owned backing array.
- Verify snapshot views preserve their len/cap windows and do not share element addresses across the boundary.
- Mutate/append within one cloned view and verify the adjacent cloned view remains unchanged.
- Verify the caller-owned backing arrays remain unchanged.
- Change production code only if a reproducible defect is found.

## Checklist

- [x] Review address-sorted region coalescing boundary condition (`view.pointer >= lastEnd` starts a new region).
- [x] Archive this incremental plan before implementation.
- [ ] Add focused adjacent-region test to existing `parser/parser_test.go`.
- [ ] Update development plan, status, and log.
- [ ] Execute gofmt and focused/full tests if a runnable checkout is available; otherwise leave validation unverified.
- [ ] Record CI diagnostics without allowing CI failure to block subsequent work.

## Completion criteria

Adjacent full-capacity slice ranges remain independent in Parser snapshots for both supported slice payload types, while existing true-overlap alias behavior remains covered by earlier tests.
