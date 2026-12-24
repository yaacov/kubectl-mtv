#!/bin/bash
# check-settings-schema.sh — verify kubectl-mtv's category pins against the
# ForkliftController spec in the forklift Go source. Offline; no cluster
# connection needed. Intended as a CI helper.
#
# categoryByName (categories_generated.go) pins a display category per field
# and also drives the default view (the feature category is visible without
# --all). Fields pinned there that do NOT exist in the spec are reported and
# cause a non-zero exit — upstream removed or renamed the field; investigate
# before updating the pins.
#
# Fields present in the spec but not in categoryByName are reported as
# informational only (they are shown under "unclassified"); no action required.
#
# Usage:
#   ./scripts/check-settings-schema.sh [path-to-forkliftcontroller.go]
#
# Defaults to the forklift module version selected by go.mod
# (resolved via `go list -m`, works with or without vendor/).
#
# Requires: python3, go (when no path argument is given).

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
CATEGORIES="$ROOT/pkg/cmd/settings/categories_generated.go"

if [[ $# -gt 1 ]]; then
    echo "Usage: $0 [path-to-forkliftcontroller.go]" >&2
    exit 2
fi

SOURCE="${1:-}"
if [[ -z "$SOURCE" ]]; then
    # Prefer the module cache (works even without vendor/); fall back to vendor/.
    MODULE_DIR="$(GOFLAGS=-mod=mod go list -m -f '{{.Dir}}' github.com/kubev2v/forklift 2>/dev/null || true)"
    for candidate in \
        "${MODULE_DIR:+$MODULE_DIR/pkg/apis/forklift/v1beta1/forkliftcontroller.go}" \
        "$ROOT/vendor/github.com/kubev2v/forklift/pkg/apis/forklift/v1beta1/forkliftcontroller.go"; do
        if [[ -n "$candidate" && -f "$candidate" ]]; then
            SOURCE="$candidate"
            break
        fi
    done
fi

if [[ -z "$SOURCE" || ! -f "$SOURCE" ]]; then
    echo "error: forkliftcontroller.go not found (tried module cache and vendor/)" >&2
    echo "pass the path explicitly: $0 path/to/forkliftcontroller.go" >&2
    exit 2
fi

python3 - "$SOURCE" "$CATEGORIES" <<'PYEOF'
import re, sys

source, categories_path = sys.argv[1:3]

src = open(source).read()
names = set(re.findall(r'json:"([a-z0-9_]+)(?:,[^"]*)?"', src))
# metadata/spec/status are the wrapping type's fields; "items" is the
# List type's element field. None of these are spec settings.
schema_set = names - {"metadata", "spec", "status", "items"}

cat_src = open(categories_path).read()
pinned = set(re.findall(r'^\t"([a-z0-9_]+)":', cat_src, re.M))
feature_pins = set(re.findall(r'^\t"([a-z0-9_]+)":\s+CategoryFeature,$', cat_src, re.M))

missing_pinned = sorted(pinned - schema_set)   # gates CI
unclassified = sorted(schema_set - pinned)     # informational only

print("Schema source: %s" % source)
print("Fields in schema: %d" % len(schema_set))
print("Pinned categories: %d (feature category, shown in the default view: %d)" % (len(pinned), len(feature_pins)))
print()

fail = False
if missing_pinned:
    fail = True
    print("MISSING from spec (categoryByName) — investigate upstream removal/rename; fix the pin once confirmed:")
    for n in missing_pinned:
        print("  - %s" % n)
    print()
if unclassified:
    print("Uncategorized in schema (shown as 'unclassified', informational only):")
    for n in unclassified:
        print("  - %s" % n)
    print()

if fail:
    sys.exit(1)
print("OK: category pins match the schema.")
PYEOF
