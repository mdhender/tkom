#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 || ! $1 =~ ^[a-zA-Z0-9_][a-zA-Z0-9_.@-]*$ ]]; then
    echo 'Usage: scripts/deploy.sh SSH_TARGET' >&2
    exit 2
fi
cd "$(dirname "$0")/.."
dir=${DEPLOY_DIR:-/opt/tkom}
if [[ ! $dir =~ ^/[a-zA-Z0-9_./-]+$ ]]; then
    echo 'DEPLOY_DIR must be an absolute path without spaces or shell metacharacters' >&2
    exit 2
fi

build=$(mktemp -d)
trap 'rm -rf "$build"' EXIT
npm run build
test -s public/build/manifest.json
CGO_ENABLED=0 GOOS=linux GOARCH=${DEPLOY_ARCH:-amd64} go build -o "$build/app" .

# Extract into a new directory so neither stale assets nor a Vite hot file survive.
COPYFILE_DISABLE=1 tar --no-xattrs -czf "$build/release.tar.gz" --exclude=public/hot \
    public scripts/activate.sh -C "$build" app
ssh "$1" "set -eu
    cd '$dir'
    exec 9>.deploy.lock
    flock -n 9 || { echo 'Another deployment is running' >&2; exit 1; }
    release=\$(mktemp -d releases/\$(date -u +%Y%m%dT%H%M%SZ)-XXXXXX)
    tar --no-same-owner -xzf - -C \"\$release\"
    cd \"\$release\"
    bash scripts/activate.sh" < "$build/release.tar.gz"

url=${HEALTH_URL:-https://tkom.pbbgaming.com/up}
for attempt in {1..10}; do
    if status=$(curl -sS --max-time 5 -o /dev/null -w '%{http_code}' "$url") && [[ $status == 200 ]]; then
        echo "Healthy: $url"
        exit 0
    fi
    sleep 2
done
echo "Health check failed: $url. Inspect tkom.service and follow DEPLOYMENT.md before rolling back." >&2
exit 1
