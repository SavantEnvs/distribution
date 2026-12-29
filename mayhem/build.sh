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

mkdir -p "$SRC/mayhem-build"

# NOTE: the template's go_runtime_ready.c shim is NOT linked: the pinned go-fuzz-build already
# exports LLVMFuzzerInitialize from its cgo wrapper (which waits for the Go runtime init), and linking
# the shim too fails with "multiple definition of LLVMFuzzerInitialize". Instead a tiny -gdwarf-3 anchor
# object is linked first (first CU = DWARF 3), plus lsan_off.cc (leak sanitizer off, ASan stays on).
ANCHOR_O="$SRC/mayhem-build/dwarf3_anchor.o"
$CC $GO_DEBUG_FLAGS -c "$SRC/mayhem/dwarf3_anchor.c" -o "$ANCHOR_O"
LSAN_O="$SRC/mayhem-build/lsan_off.o"
$CXX $SANITIZER_FLAGS $GO_DEBUG_FLAGS -c "$SRC/mayhem/lsan_off.cc" -o "$LSAN_O"

# One go-fuzz package per target: mayhem/<target>/fuzz.go (func Fuzz(data []byte) int).
TARGETS="fuzz_app fuzz_manifest fuzz_configuration_parse fuzz_token fuzz_access_controller fuzz_htpasswd fuzz_reference fuzz_auth_challenge fuzz_errcode fuzz_forwarded_header fuzz_notifications"
for TARGET in $TARGETS; do
  echo "=== building $TARGET (go-fuzz-build -libfuzzer) ==="
  (
    cd "$SRC/mayhem/$TARGET"
    go-fuzz-build -libfuzzer -o "$SRC/mayhem-build/$TARGET.a"
  )
  $CXX $SANITIZER_FLAGS $LIB_FUZZING_ENGINE $GO_DEBUG_FLAGS "$ANCHOR_O" "$LSAN_O" \
      "$SRC/mayhem-build/$TARGET.a" -o "/mayhem/$TARGET"
  # No `grep -q`: under pipefail nm would die of SIGPIPE.
  nm "/mayhem/$TARGET" | grep ' T LLVMFuzzerInitialize$' >/dev/null \
    || { echo "build.sh: LLVMFuzzerInitialize missing from /mayhem/$TARGET" >&2; exit 1; }
  echo "built /mayhem/$TARGET"
done

# The project's own unit tests, compiled with NORMAL flags (no sanitizers) so test.sh only RUNS them.
TESTDIR="$SRC/mayhem-build/tests"
mkdir -p "$TESTDIR"
# All offline test packages. Excluded, as they cannot run in the air-gapped grader: registry/storage/driver/{azure,gcs,s3-aws}
# (need cloud credentials), registry/storage/cache/redis (needs a redis server), tests/conformance (needs a running registry),
# health/checks (TestHTTPChecker fetches https://www.google.pt; the graded build is offline).
for pkg in configuration health health/api internal/client internal/client/auth internal/client/auth/challenge internal/client/transport internal/dcontext internal/requestutil manifest/manifestlist manifest/ocischema manifest/schema2 notifications registry registry/api/errcode registry/api/v2 registry/auth/htpasswd registry/auth/silly registry/auth/token registry/handlers registry/proxy registry/proxy/scheduler registry/storage registry/storage/cache registry/storage/cache/memory registry/storage/driver registry/storage/driver/base registry/storage/driver/filesystem registry/storage/driver/inmemory registry/storage/driver/middleware/cloudfront registry/storage/driver/middleware/redirect registry/storage/driver/middleware/rewrite tracing; do
  go test -c -o "$TESTDIR/$(echo "$pkg" | tr / _).test" "./$pkg"
done

# (EDIT) Build the project's TEST suite too, with NORMAL flags (a clean build) so
# mayhem/test.sh only RUNS it. Go's own `go test` compiles on demand; if you want a
# pre-built runner, `go test -c` the relevant packages here and stash the binaries.
echo "build.sh complete"
