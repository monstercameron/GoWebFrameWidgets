#!/usr/bin/env bash
# Ensure the isolated dependency graph accepts a real widget and rejects a
# consumer compiled against an incompatible framework type.
set -euo pipefail
dir=$(mktemp -d "$RUNNER_TEMP/widgets-probe.XXXXXX")
cat > "$dir/compatible.go" <<'GO'
package probe

import (
    "context"
    "github.com/monstercameron/GoWebFrameWerks/h"
    "github.com/monstercameron/GoWebFrameWidgets/kit"
)

var _ func(context.Context, kit.ButtonOpts) h.Node = kit.Button
GO
go build "$dir/compatible.go"
sed 's/) h.Node =/) h.Event =/' "$dir/compatible.go" > "$dir/incompatible.go"
if go build "$dir/incompatible.go" > "$dir/compiler.log" 2>&1; then
    echo 'incompatible widget returned an event instead of a node but compiled' >&2
    exit 1
fi
if ! grep -q 'cannot use kit.Button' "$dir/compiler.log"; then
    cat "$dir/compiler.log" >&2
    exit 1
fi
echo 'Matched the widget renderer signature and rejected the incompatible event result.'
