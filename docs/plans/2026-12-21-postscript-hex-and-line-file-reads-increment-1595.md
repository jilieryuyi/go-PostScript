# Increment 1595 — hexadecimal and line-oriented file reads

## Goal
Extend the caller-authorized runtime File stream with LanguageLevel 1 readhexstring and readline operators, preserving byte-accurate PostScript string behavior and stream position.

## Work items
- [x] Add one-byte pushback to object.File, restricted to the most recently read byte, for CR/LF disambiguation.
- [x] Keep pushback serialized with Read, Write, and Close; invalidate unread eligibility after writes and reject pushback after close.
- [x] Implement readhexstring with PostScript whitespace skipping, case-insensitive hexadecimal digits, odd-nibble zero padding at EOF, and full-buffer/EOF boolean results.
- [x] Implement readline for LF, CR, and CRLF; preserve the byte following a bare CR.
- [x] Return a substring view containing only bytes actually read; preserve unread target suffix bytes.
- [x] Reject closed/unreadable files, malformed/non-writable target strings, and invalid hex digits without changing operands or target contents.
- [x] Group File pushback tests in object/object_test.go and operator tests in vm/vm_test.go; add no test files.
- [ ] Run gofmt, focused/full tests, Race, all Fuzz targets, Vet, and Lexer/Parser 100% coverage; repair all CI failures.

## Semantics and boundaries
- readhexstring ignores PostScript whitespace (NUL, TAB, LF, FF, CR, SPACE), accepts upper/lowercase hex, and pads a final unmatched high nibble with a zero low nibble at EOF.
- readline strips LF, CR, or CRLF terminators. If a CR is followed by a non-LF byte, that byte is pushed back for the next read.
- Both operators stop when the destination string is full; their boolean reports whether the complete requested read condition was reached (destination filled for readhexstring, line terminator consumed for readline).
- File objects continue to wrap only caller-authorized I/O endpoints; no path opening or ambient filesystem access is added.

## Progress
Implementation and grouped regression tests committed directly to main. Hosted CI acceptance pending.
