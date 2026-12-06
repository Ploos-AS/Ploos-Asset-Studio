# Local Linux container deployment

The image uses a Go Alpine builder and non-root Alpine runtime (UID/GID 10001).
Linux host networking preserves the existing numeric loopback-only listener and
Host/Origin checks. It sacrifices network namespace isolation; do not expose
this service via a public reverse proxy. No ports mapping is needed.

Prepare an existing private data directory containing assets.db (created by
the import CLI). Stop any other writer first. For a dedicated deployment copy,
set ownership to 10001:10001 and directory mode 0700, database mode 0600.
Do not recursively change ownership of an unrelated directory.

Set PLOOS_ASSET_STUDIO_PASSWORD in the shell, then run docker compose up -d --build.
Open http://127.0.0.1:18095 on the Linux host and authenticate as local.
The password is visible to privileged Docker administrators. Healthcheck is
process-level only. Fresh database initialization, image publication, multiarch
build qualification and backup/restore are separate tasks.
