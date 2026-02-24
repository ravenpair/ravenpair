#!/usr/bin/env bash
set -euo pipefail

# Generates Go code from proto files using buf.
# Requires: buf (https://buf.build/docs/installation)

cd "$(dirname "$0")/.."

echo "Generating proto..."
buf generate

echo "Done. Generated files in api/gen/"
