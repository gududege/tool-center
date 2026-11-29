#!/usr/bin/env bash
# Read info.version from build/config.yml.
# Parse with YAML rather than grep/awk line matching, so comments or field reordering cannot cause misreads.
# Prefers Python + PyYAML (bundled on GitHub ubuntu runners), falling back to Ruby's psych.
# Usage: VERSION="$(bash .github/scripts/read-version.sh)"
set -euo pipefail

read_with_python() {
  python3 - <<'PY'
import sys
import yaml

with open("build/config.yml", encoding="utf-8") as fh:
    cfg = yaml.safe_load(fh) or {}

version = str((cfg.get("info") or {}).get("version") or "").strip()
if not version:
    sys.exit("build/config.yml: info.version is missing")
print(version)
PY
}

read_with_ruby() {
  ruby -ryaml -e '
    cfg = YAML.load_file("build/config.yml") || {}
    version = ((cfg["info"] || {})["version"] || "").to_s.strip
    abort("build/config.yml: info.version is missing") if version.empty?
    puts version
  '
}

if python3 -c "import yaml" >/dev/null 2>&1; then
  read_with_python
elif command -v ruby >/dev/null 2>&1; then
  read_with_ruby
else
  echo "read-version: neither PyYAML (python3) nor ruby is available" >&2
  exit 1
fi
