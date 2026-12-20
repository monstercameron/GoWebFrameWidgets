#!/usr/bin/env bash
# Produces informational coverage and Wasm size reports. No value is a gate.
set -uo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"
out=${1:-.fw/measure}
baseline=${2:-}
mkdir -p "$out" || exit 1
# Baseline builds change directories. Keep every result under the report directory.
out=$(cd "$out" && pwd) || exit 1

go version > "$out/toolchain.txt" 2>&1 || true
go list -m -f 'GoWebFrameWerks {{.Version}}' github.com/monstercameron/GoWebFrameWerks >> "$out/toolchain.txt" 2>&1 || true

set +e
go test -count=1 -coverprofile="$out/coverage.out" ./... > "$out/coverage-packages.txt" 2>&1
coverage_status=$?
set -e
if [ -f "$out/coverage.out" ]; then
  go tool cover -func="$out/coverage.out" > "$out/coverage-functions.txt" 2>&1 || true
fi
printf 'go test exit status: %s\n' "$coverage_status" >> "$out/coverage-packages.txt"

fixtures=(shell button datatable families catalogue showcase)
# Generate each catalogue from its own release. Copying current constructors
# to the previous release would require APIs that did not yet exist.
go run ./scripts/catalogue . > "$out/catalogue.go"
if [ -n "$baseline" ]; then
  go run ./scripts/catalogue "$baseline" > "$out/baseline-catalogue.go"
fi
: > "$out/wasm-sizes.csv"
for fixture in "${fixtures[@]}"; do
  rm -f "$out/$fixture-deps.txt"
  package=./tests/measure/fixtures/$fixture
  if [ "$fixture" = showcase ]; then package=./cmd/client; fi
  if [ "$fixture" = catalogue ]; then package="$out/catalogue.go"; fi
  wasm="$out/$fixture.wasm"
  gzip_file="$wasm.gz"
  if GOOS=js GOARCH=wasm go build -tags production -trimpath -ldflags='-s -w -dumpdep' -o "$wasm" "$package" > "$out/$fixture-build.log" 2>&1; then
    gzip -n -9 -c "$wasm" > "$gzip_file"
    raw=$(wc -c < "$wasm" | tr -d ' ')
    compressed=$(wc -c < "$gzip_file" | tr -d ' ')
    printf '%s,%s,%s\n' "$fixture" "$raw" "$compressed" >> "$out/wasm-sizes.csv"
    # Only count symbols reached by the linker, not package imports or type strings.
    awk '$2 == "->" && $3 ~ /^github[.]com\/monstercameron\/GoWebFrameWerks\// {print $3}' "$out/$fixture-build.log" | sort -u > "$out/$fixture-deps.txt"
    gzip -f -9 "$out/$fixture-build.log"
  else
    printf '%s,build failed,\n' "$fixture" >> "$out/wasm-sizes.csv"
  fi
done

if [ -n "$baseline" ]; then
  {
    echo "Previous release source: ${BASELINE_TAG:-$(git -C "$baseline" describe --tags --exact-match 2>/dev/null || git -C "$baseline" rev-parse --short HEAD 2>/dev/null || echo "archived source")}"
    (cd "$baseline" && go version)
    (cd "$baseline" && go list -m -f 'GoWebFrameWerks {{.Version}}' github.com/monstercameron/GoWebFrameWerks)
  } >> "$out/toolchain.txt" 2>&1
  : > "$out/wasm-baseline-sizes.csv"
  for fixture in "${fixtures[@]}"; do
    package=./tests/measure/fixtures/$fixture
    if [ "$fixture" = showcase ]; then package=./cmd/client; fi
    if [ "$fixture" = catalogue ]; then package="$out/baseline-catalogue.go"; fi
    wasm="$out/baseline-$fixture.wasm"
    if (cd "$baseline" && GOOS=js GOARCH=wasm go build -tags production -trimpath -ldflags='-s -w -dumpdep' -o "$wasm" "$package") > "$out/baseline-$fixture-build.log" 2>&1; then
      gzip -f -9 "$out/baseline-$fixture-build.log"
      gzip -n -9 -c "$wasm" > "$wasm.gz"
      raw=$(wc -c < "$wasm" | tr -d ' ')
      compressed=$(wc -c < "$wasm.gz" | tr -d ' ')
      printf '%s,%s,%s\n' "$fixture" "$raw" "$compressed" >> "$out/wasm-baseline-sizes.csv"
    else
      printf '%s,build failed,\n' "$fixture" >> "$out/wasm-baseline-sizes.csv"
    fi
  done
fi

if [ -f "$out/changes.diff" ] && [ -f "$out/coverage.out" ]; then
  python3 scripts/coverage_delta.py --profile "$out/coverage.out" --diff "$out/changes.diff" --output "$out/changed-coverage.md" || true
fi

{
  echo '# Informational measurement report'
  echo
  echo 'No size, coverage, startup, or performance thresholds are applied by this report.'
  echo
  echo '## Toolchain'
  echo '```'
  cat "$out/toolchain.txt"
  echo '```'
  echo
  echo '## Package coverage'
  echo '```'
  cat "$out/coverage-packages.txt"
  echo '```'
  echo
  echo '## Wasm artifact sizes'
  echo 'Raw and gzip bytes, built with production tags, trimpath and stripped symbols.'
  echo
  echo '| Fixture | Raw bytes | Gzip bytes | Delta raw vs shell | Delta gzip vs shell |'
  echo '| --- | ---: | ---: | ---: | ---: |'
  shell_sizes=$(awk -F, '$1 == "shell" { print $2 "," $3 }' "$out/wasm-sizes.csv")
  shell_raw=${shell_sizes%%,*}; shell_gzip=${shell_sizes#*,}
  while IFS=, read -r name raw gz; do
    if [[ "$raw" =~ ^[0-9]+$ && "$gz" =~ ^[0-9]+$ && "$shell_raw" =~ ^[0-9]+$ && "$shell_gzip" =~ ^[0-9]+$ ]]; then
      delta_raw=$((raw - shell_raw)); delta_gzip=$((gz - shell_gzip))
    else
      delta_raw=unavailable; delta_gzip=unavailable
    fi
    printf '| %s | %s | %s | %s | %s |\n' "$name" "$raw" "${gz:---}" "$delta_raw" "$delta_gzip"
  done < "$out/wasm-sizes.csv"
  if [ -n "$baseline" ]; then
    echo
    echo '## Previous release comparison'
    echo "Baseline: $(git -C "$baseline" describe --tags --exact-match 2>/dev/null || git -C "$baseline" rev-parse --short HEAD 2>/dev/null || echo "archived source")"
    echo
    echo '| Fixture | Raw delta (bytes) | Gzip delta (bytes) |'
    echo '| --- | ---: | ---: |'
    while IFS=, read -r name raw gz; do
      old=$(awk -F, -v n="$name" '$1 == n {print $2 "," $3}' "$out/wasm-baseline-sizes.csv")
      oldraw=${old%%,*}; oldgz=${old#*,}
      if [[ "$raw" =~ ^[0-9]+$ && "$oldraw" =~ ^[0-9]+$ && "$gz" =~ ^[0-9]+$ && "$oldgz" =~ ^[0-9]+$ ]]; then
        printf '| %s | %s | %s |\n' "$name" "$((raw - oldraw))" "$((gz - oldgz))"
      else
        printf '| %s | unavailable | unavailable |\n' "$name"
      fi
    done < "$out/wasm-sizes.csv"
  fi
  echo
  echo '## Coverage by function'
  echo 'See `coverage-functions.txt` for the complete function-level output and `coverage.out` for the profile.'
  if [ -f "$out/coverage-functions.txt" ]; then
    echo
    echo 'Functions below full statement coverage:'
    echo '```'
    awk '$NF ~ /^[0-9.]+%$/ && $NF != "100.0%" && $1 != "total:" { print }' "$out/coverage-functions.txt"
    echo '```'
  fi
  if [ -f "$out/changed-coverage.md" ]; then
    echo
    cat "$out/changed-coverage.md"
  fi
  echo
  echo '## Optional package linkage'
  echo 'Reachable framework symbols from the Go linker (-dumpdep). Inlined code may have no separate symbol.'
  echo
  echo '| Fixture | parallel | anim | web |'
  echo '| --- | --- | --- | --- |'
  for fixture in "${fixtures[@]}"; do
    deps="$out/$fixture-deps.txt"
    linked() {
      pattern="/$1[.]"
      if [ "$1" = web ]; then pattern='/web(/|[.])'; fi
      if [ ! -s "$deps" ]; then echo unavailable
      elif grep -Eq "$pattern" "$deps"; then echo yes
      else echo no
      fi
    }
    printf '| %s | %s | %s | %s |\n' "$fixture" "$(linked parallel)" "$(linked anim)" "$(linked web)"
  done
} > "$out/report.md"

cat "$out/report.md"
