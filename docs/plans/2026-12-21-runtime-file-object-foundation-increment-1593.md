# Increment 1593 — runtime File object foundation

## Goal
Introduce a capability-limited runtime File object as the prerequisite for LanguageLevel 1 file/stream operators, without granting filesystem access or opening paths inside the object package.

## Work items
- [x] Add FileKind to the object kind model and its diagnostic string.
- [x] Add FileAccess modes for read-only, write-only, and read-write resources.
- [x] Wrap caller-authorized io.Reader/io.Writer/io.Closer endpoints; keep path resolution and sandbox policy outside object.
- [x] Enforce directional read/write access and reject invalid endpoint/access combinations.
- [x] Serialize I/O and Close, reject operations after close, and make repeated Close explicit.
- [x] Group object File tests in existing object/object_test.go; do not add a test file.
- [ ] Run gofmt, focused object tests, full suite, Race, all Fuzz targets, Vet, and Lexer/Parser 100% coverage; repair CI failures.

## Security boundary
NewFile accepts already-authorized I/O endpoints only. It does not open paths, inspect the host filesystem, or grant ambient access. Filesystem policy, path resolution, quotas, and runtime capability configuration remain responsibilities of a later VM/runtime layer.

## Progress
Implementation and grouped tests are committed directly to main. Hosted CI acceptance is pending.
