#!/usr/bin/env bash
set -euo pipefail

commit=$(git rev-parse HEAD)
version="dev-${commit:0:12}"
built=$(date -u +%FT%TZ)
flags="-X main.version=$version -X main.commit=$commit -X main.date=$built"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

for target in windows-amd64 linux-amd64 linux-arm64 darwin-amd64 darwin-arm64; do
  os=${target%-*}
  arch=${target#*-}
  dir="$work/$target"
  dest="dist/$target"
  mkdir -p "$dir" "$dest"
  exe=myresume
  if [[ $os == windows ]]; then exe+=.exe; fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "$flags" -o "$dir/$exe" ./cmd/myresume
  info=$(go version -m "$dir/$exe")
  grep -Fq "GOOS=$os" <<< "$info"
  grep -Fq "GOARCH=$arch" <<< "$info"
  grep -Fq "vcs.revision=$commit" <<< "$info"
  (cd "$dir" && sha256sum "$exe" > SHA256SUMS && sha256sum -c SHA256SUMS)
  if [[ $target == linux-amd64 && $(go env GOHOSTOS) == linux ]]; then
    output=$("$dir/$exe" version)
    echo "$output"
    grep -Fxq "myresume $version" <<< "$output"
    grep -Fxq "Commit: $commit" <<< "$output"
    grep -Fxq "Built: $built" <<< "$output"
  fi
  if [[ $os == windows ]]; then
    cp "$dir/$exe" "$dir/SHA256SUMS" "$dest/"
  else
    # Set POSIX permissions explicitly even when packaging on Windows.
    archive="$work/$target.tar"
    tar --owner=0 --group=0 --mode=0755 -cf "$archive" -C "$dir" "$exe"
    tar --owner=0 --group=0 --mode=0644 -rf "$archive" -C "$dir" SHA256SUMS
    gzip -c "$archive" > "$dest/myresume-$target.tar.gz"
  fi
done
