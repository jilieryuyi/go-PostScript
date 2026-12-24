# Increment 3661 — coverprofile line-range parser correction

## Finding
AWK's `.` regular-expression metacharacter matches any character. Using it as the split separator for Go coverprofile coordinates could split the line/column string incorrectly.

## Change
Use the character class `[.]` to split the start and end coordinates on a literal dot. No coverage gate or filtering behavior changed.

## Validation
- User reported `go test ./... -json -timeout=300s` passed before this shell-only correction.
- Shell syntax check, representative coverprofile parser fixture, and `./coverage.sh` have not been run in this environment.
- CI ignored.

## Status
IMPLEMENTED / VALIDATION PENDING / 90%.
