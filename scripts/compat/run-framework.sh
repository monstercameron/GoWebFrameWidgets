#!/usr/bin/env bash
set -euo pipefail

framework_tag=${1:?framework tag required}
lane=${2:?lane must be release or development}
widgets_tag=${3:-}
module=github.com/monstercameron/GoWebFrameWerks
widgets_module=github.com/monstercameron/GoWebFrameWidgets
root=$GITHUB_WORKSPACE
framework_dir=$(go mod download -json "$module@$framework_tag" | python3 -c 'import json,sys; print(json.load(sys.stdin)["Dir"])')
go install "$module/cmd/fw@$framework_tag"

if [[ $lane == release ]]; then
	[[ -n "$widgets_tag" ]] || { echo 'Widgets release tag is required for the release lane' >&2; exit 2; }
	widgets_dir=$(go mod download -json "$widgets_module@$widgets_tag" | python3 -c 'import json,sys; print(json.load(sys.stdin)["Dir"])')
	root=$(mktemp -d "$RUNNER_TEMP/widgets-release.XXXXXX")
	cp -R "$widgets_dir/." "$root/"
	chmod -R u+w "$root"
fi

modfile="$RUNNER_TEMP/widgets-${lane}.mod"
cp "$root/go.mod" "$modfile"
if [[ -f $root/go.sum ]]; then cp "$root/go.sum" "${modfile%.mod}.sum"; fi
go mod edit -modfile="$modfile" -require="$module@$framework_tag"
go mod edit -modfile="$modfile" -replace="$module=$framework_dir"
export GOWORK=off
export GOFLAGS="-mod=mod -modfile=$modfile"
export GOMAXPROCS=2
cd "$root"

echo "Compatibility lane: $lane"
echo "Framework requested: $framework_tag"
if [[ $lane == release ]]; then
	echo "Widgets selected: $widgets_tag"
else
	echo "Widgets development commit: $(git -C "$root" rev-parse HEAD)"
fi
selected=$(go list -m -f '{{.Version}}' "$module")
echo "Framework selected: $selected"
[[ $selected == "$framework_tag" ]] || exit 1
fw version
go list -m all
go test -p 1 -count=1 ./...
GOOS=js GOARCH=wasm go build -p 1 ./...
fw vet
fw doclint
fw build --profile release
export WIDGET_SERVER="$RUNNER_TEMP/widgets-server"
go build -tags production -o "$WIDGET_SERVER" ./cmd/server
cd tests/browser
npm ci
npx playwright install --with-deps chromium --only-shell
npm test
