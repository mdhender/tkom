#!/usr/bin/env bash
# Run by deploy.sh on the server, inside the newly extracted release.
set -euo pipefail
root=$(dirname "$(dirname "$PWD")")
release=${PWD##*/}
if ! grep -qx 'DATABASE_URL=sqlite:storage/database.sqlite' "$root/.env" ||
    ! grep -q '^APP_KEY=base64:.' "$root/.env"; then
    echo 'Check DATABASE_URL and APP_KEY against DEPLOYMENT.md before deploying.' >&2
    exit 1
fi
test -s public/build/manifest.json
test ! -e public/hot
chmod 755 . app
chmod -R go-w,a+rX public
ln -s ../../.env .env
ln -s ../../storage storage
umask 077
echo "New release: $release"

# Check that the new binary runs before interrupting the existing service.
runuser -u tkom -- ./app list >/dev/null
if [[ -L $root/current ]]; then
    if [[ ! -s storage/database.sqlite ]]; then
        echo 'Missing live database. Restore it before deploying.' >&2
        exit 1
    fi
    echo "Previous release: $(readlink "$root/current")"
    backup="storage/backups/$release.sqlite"
    runuser -u tkom -- mkdir -p storage/backups
    systemctl stop tkom
    if ! runuser -u tkom -- sqlite3 -readonly storage/database.sqlite ".backup $backup"; then
        systemctl start tkom
        exit 1
    fi
    echo "Pre-migration backup: $root/$backup"
elif [[ -e $root/current || -e storage/database.sqlite ]]; then
    echo 'Unexpected installation state. Inspect current and storage before continuing.' >&2
    exit 1
fi

# A failed migration may have applied some changes. Leave the service stopped
# and the previous release selected until the operator checks the schema.
runuser -u tkom -- ./app migrate --force
ln -sT "releases/$release" "$root/next"
mv -Tf "$root/next" "$root/current"
systemctl start tkom
