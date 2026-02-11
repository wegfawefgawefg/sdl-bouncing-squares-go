#!/usr/bin/env bash
set -euo pipefail

if command -v go >/dev/null 2>&1; then
  exec go "$@"
fi

if [[ -x "$HOME/.local/go/bin/go" ]]; then
  exec "$HOME/.local/go/bin/go" "$@"
fi

if [[ -x /usr/local/go/bin/go ]]; then
  exec /usr/local/go/bin/go "$@"
fi

echo "error: go not found (not in PATH, and neither $HOME/.local/go/bin/go nor /usr/local/go/bin/go are present)" >&2
exit 127
