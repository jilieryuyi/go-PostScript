#!/usr/bin/env bash
# Run correctness checks and maintained PDF/render benchmarks.
# Default: concise PASS/FAIL output; failed command details are shown automatically.
# Optional verbose output: TEST_VERBOSE=1 bash test.sh
# Optional full console log: bash test.sh 2>&1 | tee test-results.log

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

LOG_FILE="$(mktemp "${TMPDIR:-/tmp}/go-postscript-test.XXXXXX")"
FAILURE_LOG="$ROOT_DIR/test-failure.log"
trap 'rm -f "$LOG_FILE"' EXIT
rm -f "$FAILURE_LOG"

STEP=0
TOTAL=6
STARTED_AT=$SECONDS

run() {
  local description="$1"
  shift
  STEP=$((STEP + 1))

  printf '[%d/%d] %s ... ' "$STEP" "$TOTAL" "$description"

  if "$@" >"$LOG_FILE" 2>&1; then
    printf 'PASS'
    if [[ "${TEST_VERBOSE:-0}" == "1" ]]; then
      printf '\n'
      cat "$LOG_FILE"
    fi
    printf '\n'
  else
    local status=$?
    printf 'FAIL (exit %d)\n' "$status"
    cp "$LOG_FILE" "$FAILURE_LOG"
    printf '%s\n' '--- 最近 100 行错误输出 ---'
    tail -n 100 "$LOG_FILE"
    printf '%s\n' '--- 完整失败日志已保存到 test-failure.log ---'
    return "$status"
  fi
}

printf 'go-postscript checks (Go %s)\n' "$(go version | awk '{print $3}')"

# 1. Complete correctness suite.
run "完整测试 go test ./..." go test ./... -json -timeout=300s

# 2. Static analysis.
run "静态检查 go vet ./..." go vet ./...

# 3. Raster PDF: repeated-page reuse, large translucent and opaque pages.
run "Raster PDF benchmarks" go test ./render -run '^$' -bench '^BenchmarkBuildRasterPagesPDF(MultiPage|LargeTranslucentPages|LargeOpaquePages)$' -benchmem -count=3

# 4. Resize paths: same-size copy, direct-region vs crop, and scenario matrix.
run "Resize benchmarks" go test ./render -run '^$' -bench 'BenchmarkResizePageRegion' -benchmem -count=3

# 5. PDF raster validation and alpha unpremultiplication microbenchmarks.
run "PDF raster validation benchmarks" go test ./render -run '^$' -bench '^BenchmarkPDFRaster(RGBAUnpremultiplication|ObjectValidation)$' -benchmem -count=3

# 6. Vector PDF resource reuse: combined resources, fonts/CMaps, and image index.
# Use multiple iterations per sample; this is more reliable than -benchtime=1x.
run "Vector PDF resource benchmarks" go test ./render -run '^$' -bench 'BenchmarkBuildVectorPagesPDF(CombinedResources|FontResources|ImageResourceIndex)$' -benchmem -benchtime=3x -count=3

printf '全部 %d 项检查通过，用时 %d 秒。\n' "$TOTAL" "$((SECONDS - STARTED_AT))"
