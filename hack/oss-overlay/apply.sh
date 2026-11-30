#!/usr/bin/env bash
# Replace the generated code of this repo with fresh output of the internal
# openapi generator, then apply the OSS-only changes the generator does not
# produce.
#
# Usage: hack/oss-overlay/apply.sh <generated-dir>
#   <generated-dir> is the `generated/` directory written by the internal
#   repo's batch_gen_3gpp.sh (3GPP track only), e.g.
#     RELEASE_VERSION=19 SPEC_DESC=specDesc.oss.json bash batch_gen_3gpp.sh --skip-cms
#
# Requires: python3, gofumpt.
set -euo pipefail

GEN=$(realpath "$1")
ROOT=$(cd "$(dirname "$0")/../.." && pwd)
HERE="$ROOT/hack/oss-overlay"
[ -d "$GEN/models" ] || { echo "apply.sh: $GEN/models not found" >&2; exit 1; }
cd "$ROOT"

# 1. Set aside hand-written files: every *_test.go under generated areas,
#    plus the files listed in keep.txt.
KEEP=$(mktemp -d)
trap 'rm -rf "$KEEP"' EXIT
{
    ls models/*_test.go */*/*_test.go 2>/dev/null | grep -v -E '^(mediatype|oauth)/' || true
    grep -v -E '^\s*(#|$)' "$HERE/keep.txt"
} | while read -r f; do
    [ -f "$f" ] || { echo "apply.sh: keep entry $f missing" >&2; exit 1; }
    mkdir -p "$KEEP/$(dirname "$f")"; cp "$f" "$KEEP/$f"
done

# 2. Replace the generated service directories and remove stale ones.
for d in "$GEN"/*/*/; do
    nf=$(basename "$(dirname "$d")"); svc=$(basename "$d")
    case "$nf" in models|logs) continue ;; esac
    rm -rf "${nf:?}/${svc:?}"; mkdir -p "$nf"; cp -r "$d" "$nf/$svc"
    rm -f "$nf/$svc/.openapi-generated"
    rmdir "$nf/$svc/models" 2>/dev/null || true   # emptied by batch_gen_3gpp.sh
done
for d in */*/; do
    nf=${d%%/*}; svc=$(basename "$d")
    case "$nf" in models|mediatype|oauth|decode|encode|hack) continue ;; esac
    if [ -f "$d/configuration.go" ] && [ ! -d "$GEN/$nf/$svc" ]; then
        echo "Removing stale generated directory $nf/$svc"; rm -rf "$d"
    fi
done

# 3. Replace models/.
rm -rf models; cp -r "$GEN/models" models

# 4. Restore hand-written files.
cp -r "$KEEP"/. .

# 5. Module path of the internal repo -> this repo.
grep -rl 'bitbucket.org/free5GC/openapi' --include='*.go' . | xargs -r sed -i 's#bitbucket.org/free5GC/openapi#github.com/free5gc/openapi#g'

# 6. OSS-only changes to generated files.
python3 "$HERE/overlay.py" "$ROOT"
gofumpt -w models */*/configuration.go
echo "apply.sh: done"
