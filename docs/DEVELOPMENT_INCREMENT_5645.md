# Development Increment 5645

## DeviceN TintTransform execute-access regression

The latest root `debug.log` reruns the Increment 5643 cross-backend Separation interpolation tests and reports success (`render 2.054s`, exit 0). It does not execute the new Increment 5644 VM access regression, so that validation remains pending.

Added a DeviceN ImageType 1 negative regression using a valid active two-colorant DeviceN space and an otherwise matching `noaccess` TintTransform procedure in the image's explicit color-space array. The test asserts `invalidaccess`, preservation of the original image dictionary operand, and absence of image-operation side effects. The corresponding Separation regression checks the same invariants.

Focused local validation is pending:

```bash
go test ./vm -run '^(TestImageDictionaryRejectsInaccessible(Separation|DeviceN)TintTransform)$' -count=1 -timeout=120s
```
