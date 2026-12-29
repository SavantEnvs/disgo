#!/usr/bin/env bash
#
# mayhem/build.sh — build this repo's go-fuzz harness(es) as sanitized libFuzzer
# binaries (OSS-Fuzz Go path: go-fuzz-build -libfuzzer + clang link). EDIT per repo.
#
# Runs inside the commit image (GO mayhem/Dockerfile) as `mayhem` in /mayhem.
# GOROOT/GOPATH/GOMODCACHE are pinned by the Dockerfile ENV (under /opt/toolchains —
# absolute, $HOME-independent).
#
# AIR-GAPPED CONTRACT (SPEC §6.5): the PATCH tier re-runs THIS script OFFLINE.
#   - This FIRST build (in CI, online) populates the module cache under $GOMODCACHE.
#   - The module cache doubles as a FILE PROXY at $GOMODCACHE/cache/download. We set
#     GOPROXY to that file proxy FIRST, network LAST: the offline re-run resolves
#     entirely from the cache, and the network fallback only fills cache-misses on
#     this first online build. -mod=mod lets go-fuzz-build's `go get` of go-fuzz-dep
#     update go.mod from the cache. (GOPROXY=off is NOT enough — it blocks reading
#     the version list from the cache, which `go get` needs.)
#   - For a FULLY self-contained tree instead: `go mod vendor` and build -mod=vendor.
set -euo pipefail

[ -n "${SOURCE_DATE_EPOCH:-}" ] || unset SOURCE_DATE_EPOCH

: "${CC:=clang}" ; : "${CXX:=clang++}" ; : "${LIB_FUZZING_ENGINE:=-fsanitize=fuzzer}"
# OSS-Fuzz Go path is ASan-only for the libFuzzer link (keep ASan regardless of base default).
: "${SANITIZER_FLAGS=-fsanitize=address}"
: "${MAYHEM_JOBS:=$(nproc)}"
export CC CXX LIB_FUZZING_ENGINE SANITIZER_FLAGS MAYHEM_JOBS
# DWARF < 4 (SPEC §6.2 item 10); the shim is the first CU.
: "${GO_DEBUG_FLAGS:=-g -gdwarf-3}"

# Resolve modules offline-first from the in-image cache; network only as a fallback.
# $(go env GOMODCACHE) reads the pinned ENV, so it is correct under ANY $HOME.
export GOFLAGS="${GOFLAGS:--mod=mod}"
export GOPROXY="${GOPROXY:-file://$(go env GOMODCACHE)/cache/download,https://proxy.golang.org,direct}"

cd "$SRC"
go version

# go-fuzz-build needs the go-fuzz-dep package on the module graph. With -mod=mod +
# the file-proxy GOPROXY this resolves from the cache offline (no-op if already present).
go get github.com/dvyukov/go-fuzz/go-fuzz-dep

# One go-fuzz package per target: <target>; the package dir mayhem/<target>/ holds its harness. Target names keep the
# legacy `discord` target for corpus continuity.
TARGETS="discord interaction gateway-event gateway-message message models voice icon"
OUT="$SRC/mayhem/out"
mkdir -p "$OUT/tests"

# LeakSanitizer off at build time (SPEC §6.2 item 15), linked into every target.
LSAN_O="$OUT/lsan_off.o"
$CXX $SANITIZER_FLAGS $GO_DEBUG_FLAGS -c "$SRC/mayhem/lsan_off.cc" -o "$LSAN_O"

# go-fuzz-build@${GO_FUZZ_VERSION} already exports LLVMFuzzerInitialize (it waits for Go's runtime init),
# so the template's go_runtime_ready.c shim would be a duplicate symbol and is not used.
for spec in $TARGETS; do
  TARGET="$spec" ; DIR="$spec"
  echo "=== building $TARGET (go-fuzz-build -libfuzzer) ==="
  ( cd "$SRC/mayhem/$DIR" && go-fuzz-build -libfuzzer -o "$OUT/$TARGET.a" )
  # Link the shim + go-fuzz archive into a libFuzzer binary with clang (ASan).
  $CXX $SANITIZER_FLAGS $LIB_FUZZING_ENGINE $GO_DEBUG_FLAGS "$LSAN_O" "$OUT/$TARGET.a" -o "$OUT/$TARGET"
  # No `grep -q`: under pipefail nm would die of SIGPIPE.
  nm "$OUT/$TARGET" | grep ' T LLVMFuzzerInitialize$' >/dev/null \
    || { echo "build.sh: LLVMFuzzerInitialize LLVMFuzzerInitialize (cgo runtime-ready export) missing from $OUT/$TARGET" >&2; exit 1; }
  echo "built $OUT/$TARGET"
done

# Upstream's own unit tests, compiled with NORMAL flags (no sanitizer) so mayhem/test.sh only RUNS them.
# Every package with *_test.go files (upstream CI runs `go test ./...`); "/" is flattened in the binary name.
for pkg in bot discord gateway handler httpserver internal/ctxhelper internal/slicehelper internal/xdebug oauth2 rest sharding voice webhook; do
  go test -c -o "$OUT/tests/${pkg//\//_}.test" "./$pkg"
done

echo "build.sh complete"
