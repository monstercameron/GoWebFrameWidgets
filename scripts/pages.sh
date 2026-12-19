#!/usr/bin/env bash
# Builds the static site GitHub Pages serves.
#
#   bash scripts/pages.sh [out-dir] [base-path]
#
# out-dir defaults to ./site and base-path, the URL path the site sits under,
# to /GoWebFrameWidgets/. Needs fw on PATH (or FW=path/to/fw) and GNU sed.
set -euo pipefail
cd "$(dirname "$0")/.."

out=${1:-site}
base=${2:-/GoWebFrameWidgets/}
base=${base%/}/
fw=${FW:-fw}

"$fw" build --config fw.pages.json --profile release
rm -rf "$out"
"$fw" export --config fw.pages.json --target github-pages --out "$out"

# fw export assumes the site is at the root of a domain (FRAMEWORK_ERRORS.md,
# FW-013). A project page sits under /<repo>/, so make the asset URLs relative
# and send a mistyped or old-style path to the matching fragment route.
sed -i 's#"/_fw/assets/#"_fw/assets/#g; s#<title>[^<]*</title>#<title>GoWebFrame Widgets</title>#' "$out/index.html"
cat > "$out/404.html" <<HTML
<!doctype html><meta charset="utf-8"><title>Redirecting</title>
<script>var b="$base",p=location.pathname;location.replace(b+(p.indexOf(b)===0&&p.length>b.length?"#/"+p.slice(b.length):""))</script>
HTML
