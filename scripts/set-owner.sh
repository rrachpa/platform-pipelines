#!/usr/bin/env bash
# Replace the OWNER placeholder with your GitHub user or organization.
# Usage: ./scripts/set-owner.sh <github-username-or-org>
set -euo pipefail

if [ $# -ne 1 ] || [[ ! "$1" =~ ^[A-Za-z0-9-]+$ ]]; then
  echo "usage: $0 <github-username-or-org>" >&2
  exit 1
fi

owner="$1"
owner_lower="$(echo "$owner" | tr '[:upper:]' '[:lower:]')"
cd "$(dirname "$0")/.."

# Image names must be lowercase; repository URLs keep the original case.
grep -rl --exclude-dir=.git --exclude=set-owner.sh 'ghcr.io/OWNER' . | while read -r f; do
  sed -i.bak "s#ghcr.io/OWNER#ghcr.io/${owner_lower}#g" "$f" && rm -f "$f.bak"
done
grep -rl --exclude-dir=.git --exclude=set-owner.sh 'OWNER' . | while read -r f; do
  sed -i.bak "s#OWNER#${owner}#g" "$f" && rm -f "$f.bak"
done

echo "Replaced OWNER with ${owner}. Review with: git diff"
