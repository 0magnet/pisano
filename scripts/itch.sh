#!/bin/sh
# Builds the itch.io bundle in OUTDIR from docs/ (run web/build.sh first):
# the desk page and its wasm, without the canonical and social meta or the
# link to the gallery that itch does not carry.
# usage: scripts/itch.sh OUTDIR
set -eu
out=${1:?usage: scripts/itch.sh OUTDIR}
cd "$(dirname "$0")/.."

rm -rf "$out"
mkdir -p "$out"
cp docs/pisano-desk.wasm docs/wasm_exec.js "$out/"

sed \
	-e '/<link rel="canonical"/d' \
	-e '/<meta property="og:/d' \
	-e '/<meta name="twitter:/d' \
	-e '/<script type="application\/ld+json">/,/<\/script>/d' \
	-e 's# A gallery of pre-generated figures is at /gallery/\.##' \
	-e '/<p><a href="gallery\/">/d' \
	docs/index.html >"$out/index.html"
