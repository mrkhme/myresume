#!/usr/bin/env bash
# Check the administrator-approved Chrome Headless Shell archive for linux/amd64.
set -euo pipefail
version=$(awk -F'"' '/^const Version = / {print $2}' internal/chromium/setup.go)
archive=$(awk -F'"' '/"linux\/amd64":.*"linux64"/ {print $6}' internal/chromium/setup.go)
[[ $version =~ ^[0-9]+(\.[0-9]+){3}$ && $archive =~ ^[a-f0-9]{64}$ ]] || exit 1
[[ ${RELEASE_TAG:-} =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 1
if [[ ${BROWSER_APPROVAL:-} != "$version:linux64:$archive" || ! ${BROWSER_EVIDENCE:-} =~ ^https://[[:alnum:]][[:alnum:].-]*(:[0-9]+)?(/[^[:space:]]*)?$ ]]; then
  echo "Missing browser redistribution review for $version:linux64:$archive" >&2
  exit 1
fi
