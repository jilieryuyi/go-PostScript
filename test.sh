#!/usr/bin/env bash
# Run the repository correctness checks and the maintained PDF/render benchmarks.
# Usage (from the repository root or any directory):
#   bash test.sh
# Optional: preserve the complete output:
#   bash test.sh 2>&1 | tee test-results.log

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

run() {
  printf '\n============================================================\n'
  printf '>>> %s\n' "$*"
  printf '============================================================\n'
  "$@"
}

printf 'Repository: %s\n' "$ROOT_DIR"
run go version

# 1. Complete correctness suite.
run go test ./... -json -timeout=300s

# 2. Static analysis.
run go vet ./...

# 3. Raster PDF: repeated-page reuse, large translucent and opaque pages.
run go test ./render -run '^$' -bench '^BenchmarkBuildRasterPagesPDF(MultiPage|LargeTranslucentPages|LargeOpaquePages)$' -benchmem -count=3

# 4. Resize paths: same-size copy, direct-region vs crop, and scenario matrix.
run go test ./render -run '^$' -bench 'BenchmarkResizePageRegion' -benchmem -count=3

# 5. PDF raster validation and alpha unpremultiplication microbenchmarks.
run go test ./render -run '^$' -bench '^BenchmarkPDFRaster(RGBAUnpremultiplication|ObjectValidation)$' -benchmem -count=3

# 6. Vector PDF resource reuse: combined resources, fonts/CMaps, and image index.
# Use multiple iterations per sample; this is more reliable than -benchtime=1x.
run go test ./render -run '^$' -bench 'BenchmarkBuildVectorPagesPDF(CombinedResources|FontResources|ImageResourceIndex)$' -benchmem -benchtime=3x -count=3

printf '\nAll checks and benchmark commands completed successfully.\n'
