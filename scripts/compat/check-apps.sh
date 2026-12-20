#!/usr/bin/env bash
# Test the applications from the pinned Werks tag without editing their modules.
set -euo pipefail
export GOWORK=off
framework=github.com/monstercameron/GoWebFrameWerks
widgets=github.com/monstercameron/GoWebFrameWidgets
source=$(cd "${1:?path to the framework checkout required}" && pwd)
root=$(pwd)
tag=$(go list -m -f '{{.Version}}' "$framework")
[[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]
tmp=$(mktemp -d "${RUNNER_TEMP:-${TMPDIR:-/tmp}}/widgets-apps.XXXXXXXX")
trap 'rm -f -- "$tmp"/*.mod "$tmp"/*.sum "$tmp"/out/*; rmdir "$tmp/out" "$tmp"' EXIT
mkdir "$tmp/out"
if command -v cygpath >/dev/null; then
  root=$(cygpath -m "$root")
  tmp=$(cygpath -m "$tmp")
fi

for app in site examples/15-restaurant; do
  (
    cd "$source/$app"
    modfile="$tmp/${app##*/}.mod"
    cp go.mod "$modfile"
    if [[ -f go.sum ]]; then cp go.sum "${modfile%.mod}.sum"; fi
    # The examples normally replace Werks with a relative checkout. Compile
    # both variants against the published framework used by this branch.
    go mod edit -modfile="$modfile" -dropreplace="$framework" -require="$framework@$tag"
    flags=(-mod=mod -modfile="$modfile")
    for version in published proposed; do
      if [[ "$version" == proposed ]]; then
        go mod edit -modfile="$modfile" -replace="$widgets=$root"
      fi
      echo "Testing $app with $version Widgets"
      go list "${flags[@]}" -m "$framework" "$widgets"
      selected=$(go list "${flags[@]}" -m -f '{{.Version}}' "$framework")
      [[ "$selected" == "$tag" ]]
      go test "${flags[@]}" -count=1 ./...
      GOOS=js GOARCH=wasm go build "${flags[@]}" -o "$tmp/out/" ./...
    done
  )
done
