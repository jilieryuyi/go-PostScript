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

## Runtime representation correction

- The latest root `debug.log` executed the focused VM group after the fixture correction. All four cases failed because TintTransform values retrieved from dictionaries can be represented as executable `ArrayKind` objects, while ImageType 1 accepted only inline `ProcedureKind` objects.
- Added `imageTintTransformProcedure` to accept either a valid inline procedure or an executable runtime array. For runtime arrays it checks execute permission first, rejects `NoAccess` as `invalidaccess`, and snapshots instructions through `ExecutableValues` so `ExecuteOnly` does not incorrectly fail the ordinary readability check.
- Both explicit Separation and DeviceN ImageType 1 parsing now use the shared normalization helper. Non-executable arrays and malformed values remain type errors; arbitrary arrays are not accepted.
- Production fix committed. The focused VM group must be rerun against this commit.
- **Next command:** `go test ./vm -run '^(TestImageDictionaryRejectsInaccessible(Separation|DeviceN)TintTransform|TestImageDictionaryAcceptsExecuteOnlyTintTransforms)$' -count=1 -timeout=120s`.

## Increment 5647 follow-up — array-backed ProcedureKind

- The new root `debug.log` still records the focused test run on `27db750`, before the latest production fix. It shows the original `must be a procedure` failures and does not validate either fix.
- Inspection of the current runtime object model identified a second representation: a dictionary-loaded procedure can retain `ProcedureKind` and access identity while its executable body is stored in a runtime `*object.Array` with `Children == nil`.
- Extended the shared TintTransform normalizer to handle this representation. It checks the procedure identity's execute access first, then snapshots the backing array with `ExecutableValues`; `noaccess` is rejected as `invalidaccess` before reading.
- The code is committed; the focused VM group must be rerun against the latest main.
- **Next command:** `go test ./vm -run '^(TestImageDictionaryRejectsInaccessible(Separation|DeviceN)TintTransform|TestImageDictionaryAcceptsExecuteOnlyTintTransforms)$' -count=1 -timeout=120s`.

## Increment 5647 fixture correction — store procedure objects explicitly

- The latest root `debug.log` reran the focused VM group against `b4b4fde` and all four cases still failed with `TintTransform must be a procedure`.
- Tracing the actual test source found the fixture issue: the ColorSpace array contained the executable name `restrictedTint`, not the procedure object returned by dictionary lookup. A literal array payload does not perform the intended `/restrictedTint load` for that element in this VM construction path.
- Rebuilt the explicit Separation and DeviceN ColorSpace arrays with `4 array` and `put`, using `/restrictedTint load` as the value stored at index 3. This ensures the image parser receives the restricted procedure object itself.
- Test fixture correction committed; rerun the focused VM group against current main before changing production parsing again.
- **Next command:** `go test ./vm -run '^(TestImageDictionaryRejectsInaccessible(Separation|DeviceN)TintTransform|TestImageDictionaryAcceptsExecuteOnlyTintTransforms)$' -count=1 -timeout=120s`.

## Increment 5647 follow-up — DeviceN fixture compile repair

The latest root `debug.log` pulled `b47c637` and failed during Go compilation, before executing the focused VM tests. The DeviceN noaccess test's source concatenation lacked the `source :=` declaration. Restored that declaration in the test fixture; no production code changed. The focused test group must be rerun against current main.

**Next focused command:** `go test ./vm -run '^(TestImageDictionaryRejectsInaccessible(Separation|DeviceN)TintTransform|TestImageDictionaryAcceptsExecuteOnlyTintTransforms)$' -count=1 -timeout=120s`.
