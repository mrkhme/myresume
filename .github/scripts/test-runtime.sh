#!/usr/bin/env bash
# Run from the repository root on a Linux Docker host.
set -euo pipefail

image=${1:-myresume:runtime}
docker build -f Dockerfile.runtime --target probe -t myresume:probe .
work=$(mktemp -d)
container=
cleanup() {
  if [[ -n "$container" ]]; then
    docker logs "$container" >&2 || true
    docker rm -f "$container" >/dev/null || true
  fi
  rm -f "$work/dev.yaml" "$work/config.yaml"
  rmdir "$work"
}
trap cleanup EXIT
printf 'basics: {name: ExampleStudio}\n' > "$work/dev.yaml"
printf 'builds: [{name: default, template: modern, formats: [html]}]\npublications:\n  - {slug: /dev, resume: dev.yaml}\n' > "$work/config.yaml"
chmod 755 "$work"
chmod 644 "$work"/*.yaml
before=$(sha256sum "$work"/*.yaml)
mount="type=bind,src=$work,dst=/data,readonly"
container=$(docker run -d --network none --mount "$mount" "$image")
[[ $(docker exec "$container" id -u) == 10001 ]]
[[ $(docker inspect -f '{{range .Mounts}}{{if eq .Destination "/data"}}{{.RW}}{{end}}{{end}}' "$container") == false ]]
docker exec "$container" sh -ec 'test -x "$HOME"/.myresume/bin/chromium-*/chrome-headless-shell'
status=0
docker run --rm --network "container:$container" myresume:probe sh -ec '
  base=http://127.0.0.1:8080
  curl -fsS --retry 8 --retry-connrefused --retry-delay 1 "$base/dev" > /tmp/page
  grep -q ExampleStudio /tmp/page
  test "$(curl -sS -o /dev/null -w "%{http_code}" "$base/config.yaml")" = 404
  curl -fsS --max-time 60 "$base/dev/download" > /tmp/document.pdf
  pdftotext /tmp/document.pdf /tmp/document.txt
  grep -q ExampleStudio /tmp/document.txt
' || status=$?
docker rm -f "$container" >/dev/null
container=
[[ $before == "$(sha256sum "$work"/*.yaml)" ]]

# Verify the documented port mapping on a free loopback port.
container=$(docker run -d --mount "$mount" -e MYRESUME_SERVER_HOST=0.0.0.0 \
  -p 127.0.0.1::8080 "$image")
address=$(docker port "$container" 8080/tcp)
page=$(curl -fsS --retry 8 --retry-connrefused --retry-delay 1 "http://$address/dev")
grep -q ExampleStudio <<< "$page"
[[ $(curl -sS -o /dev/null -w "%{http_code}" "http://$address/config.yaml") == 404 ]]
curl -fsS --max-time 60 -o /dev/null "http://$address/dev/download" || status=$?
[[ $before == "$(sha256sum "$work"/*.yaml)" ]]
exit "$status"
