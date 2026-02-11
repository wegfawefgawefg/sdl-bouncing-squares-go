#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
mkdir -p "$root/bin"
exec "$root/scripts/go.sh" build -o "$root/bin/bouncing-squares" "$root/cmd/bouncing-squares"
