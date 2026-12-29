#!/usr/bin/env bash
set -euo pipefail

# Deliberately pin the test fixture so a browser update requires a new review.
approval=159.0.8154.112:linux64:698e182d4e1144476a76e1453057a7cd8b4a5532270ff8813942df620b02a802
evidence=https://example.invalid/review
check() {
  RELEASE_TAG="$1" BROWSER_APPROVAL="$2" BROWSER_EVIDENCE="$3" \
    bash .github/scripts/check-runtime-release.sh
}
reject() {
  if check "$@" 2>/dev/null; then
    echo 'Unexpected release approval' >&2
    exit 1
  fi
}
check v1.0.0 "$approval" "$evidence"
reject dev "$approval" "$evidence"
reject v1.0.0 "" "$evidence"
reject v1.0.0 "$approval" ""
reject v1.0.0 "$approval" "http://example.invalid/review"
reject v1.0.0 "$approval" "https:///review"
reject v1.0.0 "${approval/linux64/linux-arm64}" "$evidence"
reject v1.0.0 "${approval/159./158.}" "$evidence"
reject v1.0.0 "${approval%?}0" "$evidence"
