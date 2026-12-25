# Deploying TKOM

Deploy from the repository root with Go 1.27, a Node version supported by
`package.json`, npm, Bash, tar, SSH and curl. The `dolpher` SSH alias logs in
as root on Ubuntu amd64. The app runs as `tkom`, never as root. Only the
binary and static assets run on the server; Inertia SSR is off.

## Prepare dolpher once

Run `ssh dolpher`. Check that port 8000 is free and that Caddy already has
**one** `tkom.pbbgaming.com` block pointing at `127.0.0.1:8000`:

```sh
ss -tlnp
cat /etc/caddy/Caddyfile
command -v sqlite3 tar flock runuser
```

Do not append another block or reload Caddy on dolpher. Leave
`pbem.pbbgaming.com` alone. On a fresh host, install missing tools (including
`sqlite3` for backups), point DNS at the host and add this block only if absent:

```caddyfile
tkom.pbbgaming.com {
    reverse_proxy 127.0.0.1:8000
}
```

If you edited the file, run `caddy validate --config /etc/caddy/Caddyfile && systemctl reload caddy`.
Laravel trusts forwarded headers only from loopback. Keep the app bound to loopback.

Create the account, release directory and private storage. Run these commands
only for a fresh installation. The service can read the configuration but
cannot replace it or the executable.

```sh
useradd --system --user-group --home-dir /opt/tkom --shell /usr/sbin/nologin tkom
install -d -m 0755 /opt/tkom /opt/tkom/releases
install -d -m 0700 -o tkom -g tkom /opt/tkom/storage
test -e /opt/tkom/.env || install -m 0640 -o root -g tkom /dev/null /opt/tkom/.env
```

On your **local machine**, run `go run . key:generate --show` once. In a
private editor on the server, populate `/opt/tkom/.env` below, replacing the
entire placeholder with the generated value including its `base64:` prefix.
Keep that key across deployments. Never commit it or put it in shell history.

```ini
APP_NAME="Medokh"
APP_ENV=production
APP_DEBUG=false
APP_KEY=REPLACE_WITH_GENERATED_KEY
APP_URL=https://tkom.pbbgaming.com
SERVER_HOST=127.0.0.1
SERVER_PORT=8000
LOG_CHANNEL=stderr
LOG_LEVEL=info
DATABASE_URL=sqlite:storage/database.sqlite
SESSION_DRIVER=database
SESSION_TABLE=sessions
SESSION_LIFETIME=120
SESSION_SECURE_COOKIE=true
CACHE_STORE=database
QUEUE_CONNECTION=database
INERTIA_SSR=false
MAIL_MAILER=log
```

Invitations produce links for admins to share. They do not send mail or
require Resend. No queue worker or scheduled task is required today.

Create `/etc/systemd/system/tkom.service` on the server:

```ini
[Unit]
Description=TKOM
After=network.target

[Service]
Type=simple
User=tkom
Group=tkom
UMask=0077
WorkingDirectory=/opt/tkom/current
ExecStart=/opt/tkom/current/app
Restart=on-failure
RestartSec=3
TimeoutStopSec=30

[Install]
WantedBy=multi-user.target
```

Enable the service without starting it. The first deploy creates `current`.

```sh
systemctl daemon-reload
systemctl enable tkom
```

## Deploy the first release or an update

Run locally from a trusted checkout. Stop the local development server before
`npm ci`. The script packages your working tree, including uncommitted changes.

```sh
npm ci
go test ./...
./scripts/deploy.sh dolpher
```

The [deploy script](scripts/deploy.sh) builds the frontend and a static Linux
binary, then streams an archive over SSH into a new `/opt/tkom/releases/` directory.
It excludes `public/hot` so browsers load built assets. Each release links to
the shared `.env` and `storage/`. `DEPLOY_ARCH`, `DEPLOY_DIR` and `HEALTH_URL`
override `amd64`, `/opt/tkom` and `https://tkom.pbbgaming.com/up` respectively.
For a different target, adapt the service paths and host configuration too.

Expect brief downtime on updates. [Activation](scripts/activate.sh) stops TKOM,
backs up SQLite with `.backup`, runs forward migrations as `tkom`, switches
`current` to the new release and starts the service. The script checks for
HTTP 200 over HTTPS. Save the printed previous release and backup path.
Keep independent off-host backups and prune obsolete releases and backups
as disk space requires. Never remove the active release or your rollback copy.

After the **first** successful deployment, run this in an interactive terminal
and answer the prompts. Use a unique password of at least eight characters.
The command refuses existing addresses.
Do not run the development seeders in production.

```sh
ssh -t dolpher 'cd /opt/tkom/current && runuser -u tkom -- ./app user:create-admin'
```

## Verify the release

```sh
ssh dolpher 'systemctl is-active tkom && curl -fsS http://127.0.0.1:8000/up'
curl -I https://tkom.pbbgaming.com/up
curl -I https://tkom.pbbgaming.com/dashboard
curl -I https://pbem.pbbgaming.com/
```

Expect 200 from `/up` and an HTTPS redirect to `/login` from `/dashboard`
without cookies. Open the login page, confirm the browser loads JavaScript
from `/build/` and sign in to the admin area. Check the neighboring site still
responds. For diagnostics on the host, use `journalctl -u tkom -n 50 --no-pager`
and `journalctl -u caddy -n 50 --no-pager`.

## Recover a failed deployment

Check `readlink /opt/tkom/current` and the logs first. If backup fails, the
script attempts to restart the old release. If migration fails, it leaves
TKOM stopped: some migrations may have committed. A failed health check does
not undo the switch. If the service is running, check both the local endpoint
and Caddy before reverting.

If the first migration failed before `current` existed, correct the cause and
inspect the database before retrying. With no other deploy running, set
`release` to the printed new release ID and resume on the server:

```sh
set -eu
cd /opt/tkom
test ! -e current && test ! -L current || exit 1
umask 077
(cd "releases/${release:?Set release to the new release ID}" && runuser -u tkom -- ./app migrate --force)
ln -sT "releases/$release" current
systemctl start tkom
```

For an update, stop deployments and other writers. In a root shell on dolpher,
set `previous` to the printed relative path (`releases/...`) and check the
schema is compatible before starting older code:

```sh
set -eu
cd /opt/tkom
exec 9>.deploy.lock
flock -n 9
test -x "${previous:?Set previous to the previous release path}/app"
test -s "$previous/public/build/manifest.json"
systemctl stop tkom
```

Skip the next block if the schema is compatible. **Restoring SQLite discards
writes made since the backup.** Only after approving that loss, set `backup`
to the printed absolute backup path. Verify the snapshot and preserve the
stopped database with its WAL and shared-memory files before replacing it:

```sh
test -s "${backup:?Set backup to the pre-migration snapshot}"
test "$(runuser -u tkom -- sqlite3 -readonly "$backup" 'PRAGMA integrity_check;')" = ok
saved=$(mktemp -d /opt/tkom/storage/recovery.XXXXXX)
mv storage/database.sqlite "$saved/"
for file in storage/database.sqlite-wal storage/database.sqlite-shm; do
    if test -e "$file"; then mv "$file" "$saved/"; fi
done
install -m 0600 -o tkom -g tkom "$backup" storage/database.sqlite
```

Switch the binary and assets together, then repeat the verification steps:

```sh
ln -sT "$previous" next
mv -Tf next current
systemctl start tkom
exec 9>&-
```
