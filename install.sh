#!/usr/bin/env bash
set -euo pipefail

start=1
skill=1
for arg in "$@"; do
  case "$arg" in
    --no-start) start=0 ;;
    --no-skill) skill=0 ;;
    --help|-h) echo "Usage: install.sh [--no-start] [--no-skill]"; exit 0 ;;
    *) echo "Unknown option: $arg" >&2; exit 1 ;;
  esac
done
case "$(uname -s)" in Linux) platform=linux ;; Darwin) platform=darwin ;; *) exit 1 ;; esac
case "$(uname -m)" in x86_64) arch=amd64 ;; arm64|aarch64) arch=arm64 ;; *) echo "Unsupported architecture" >&2; exit 1 ;; esac
umask 077
root="${OPENBRIDGE_INSTALL_ROOT:-$HOME/.openbridge}"
legacy="${OPENBRIDGE_INSTALL_DIR:-$root/repo}"
data="${OPENBRIDGE_DATA_DIR:-$HOME/.openbridge/data}"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
archive="openbridge-$platform-$arch.tar.gz"
release="${OPENBRIDGE_RELEASE_BASE:-https://github.com/60ke/openBridge/releases/latest/download}"
curl -fsSL "$release/$archive" -o "$tmp/$archive"
curl -fsSL "$release/SHA256SUMS" -o "$tmp/SHA256SUMS"
(
 cd "$tmp"
 awk -v name="$archive" '$2 == name {print; found++} END {if(found!=1)exit 1}' SHA256SUMS > selected
 if command -v sha256sum >/dev/null; then sha256sum -c selected; else shasum -a 256 -c selected; fi
 tar -xzf "$archive" openbridge SKILL.md
)
mkdir -p "$root/bin" "$data"
if [[ ! -e "$data/pairing.json" && -f "$legacy/.openbridge-data/pairing.json" ]]; then
  install -m 600 "$legacy/.openbridge-data/pairing.json" "$data/pairing.json"
fi
# An earlier installation can survive both closing the terminal and removing Node
# from PATH. Verify the recorded process belongs to this checkout before stopping it.
if [[ "$start" == 1 && -r "$legacy/.openbridge-data/runtime.json" ]]; then
  pid="$(sed -nE 's/.*"pid"[[:space:]]*:[[:space:]]*([0-9]+).*/\1/p' "$legacy/.openbridge-data/runtime.json")"
  if [[ "$pid" =~ ^[1-9][0-9]*$ ]]; then
    process="$(ps -p "$pid" -o command= || true)"
    case "$process" in
      *"node $legacy/packages/daemon/dist/cli/index.js serve"*|*"node $legacy/packages/daemon/dist/cli/index.js" )
        kill -TERM "$pid"
        for _ in {1..30}; do kill -0 "$pid" 2>/dev/null || break; sleep .2; done
        if kill -0 "$pid" 2>/dev/null; then echo "Legacy daemon still running" >&2; exit 1; fi ;;
    esac
  fi
fi
staged="$(mktemp "$root/bin/.openbridge.XXXXXXXX")"
install -m 755 "$tmp/openbridge" "$staged"
mv -f "$staged" "$root/bin/openbridge"
if [[ "$skill" == 1 ]]; then
  for cfg in "${CODEX_HOME:-$HOME/.codex}" "$HOME/.agents"; do
    [[ "$cfg" != "$HOME/.agents" || -d "$cfg" ]] || continue
    mkdir -p "$cfg/skills/openbridge-webbridge"
    install -m 644 "$tmp/SKILL.md" "$cfg/skills/openbridge-webbridge/SKILL.md"
  done
fi
if [[ "$start" == 1 ]]; then
  "$root/bin/openbridge" service install
  for _ in {1..20}; do "$root/bin/openbridge" status && break; sleep .5; done
  "$root/bin/openbridge" status >/dev/null
fi
echo "OpenBridge executable: $root/bin/openbridge"
echo "MCP: configure that absolute executable with argument mcp."
