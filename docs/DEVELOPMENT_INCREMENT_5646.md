# Development Increment 5646

## ImageType 1 TintTransform execute-only access semantics

- Added one table-driven VM regression covering explicit Separation and DeviceN ImageType 1 color-space arrays whose TintTransform procedures have executeonly access.
- The tests require the image operation to execute successfully, consume the image dictionary, and record exactly one image operation. This distinguishes execute-only procedures (permitted to execute) from noaccess procedures (rejected with invalidaccess by the Increment 5644/5645 checks).
- The existing noaccess regressions remain in place for both color-space families.
- **Status: IMPLEMENTED / LOCAL VALIDATION PENDING.**
- **Focused command:** `go test ./vm -run '^(TestImageDictionaryRejectsInaccessible(Separation|DeviceN)TintTransform|TestImageDictionaryAcceptsExecuteOnlyTintTransforms)$' -count=1 -timeout=120s`.

## Fixture correction after root debug.log failure

- Root debug.log showed all three cases failed before the ImageType 1 access check: procedure names were invoked instead of loaded, and executeonly/noaccess received an invalid operand.
- Corrected all four access fixtures to use `/tint load` before applying executeonly/noaccess. This preserves the procedure object rather than executing it during alias creation, eliminating the DeviceN `exch` stack-underflow setup failure.
- Production code is unchanged. The corrected focused VM group still requires local execution.
- **Next command:** `go test ./vm -run '^(TestImageDictionaryRejectsInaccessible(Separation|DeviceN)TintTransform|TestImageDictionaryAcceptsExecuteOnlyTintTransforms)$' -count=1 -timeout=120s`.
