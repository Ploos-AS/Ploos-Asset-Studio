# Offline backup and restore

Alpha deployments use offline backups. Stop the Compose service and all CLI
writers before copying data. Keep them stopped until backup completes.
Never copy only assets.db: SQLite sidecars and content directories matter.

## Backup

Run from the deployment directory on Linux, using GNU tar and coreutils.
Choose a private backup directory outside the data directory.

```sh
docker compose stop studio
sudo sh -eu -c '
umask 077
mkdir -p /var/backups/ploos-asset-studio
cd /var/backups/ploos-asset-studio
name="studio-$(date -u +%Y%m%dT%H%M%SZ)"
mkdir "$name"
tar -C "$1" -cf "$name/data.tar" data
cd "$name"
sha256sum data.tar > SHA256SUMS
sha256sum -c SHA256SUMS
tar -tf data.tar >/dev/null
' sh "$PWD"
docker compose start studio
```

If any backup step fails, do not treat the archive as complete.
Store a second encrypted copy off the host. The archive contains private
originals, metadata, prompts and rights evidence. The environment password
and deployment configuration are not included; preserve them separately.

## Restore drill

Use only archives created by a trusted administrator. Checksums detect
accidental corruption, not malicious replacement. Never extract untrusted
tar files as root.

Stop all writers before production recovery. First restore into a new
private staging directory, never over an existing data directory.

```sh
# Replace this path with the selected backup directory.
cd /var/backups/ploos-asset-studio/studio-YYYYMMDDTHHMMSSZ
sudo sha256sum -c SHA256SUMS
sudo mkdir -m 0700 restore-test
sudo tar -xf data.tar -C restore-test
sudo test -f restore-test/data/assets.db
sudo stat -c '%a %u:%g %n' restore-test/data restore-test/data/assets.db
```

Use a separate local runtime with the restored data and a different loopback
port. Verify database opening, asset listing, thumbnails, evidence integrity
and an authorized export. Confirm a revoked or missing approval blocks export.
Do not run two writers against the same restored database.

Only after a successful drill, stop production, rename the existing data
directory to a retained rollback directory, and move the verified restored
data into place on the same filesystem. Preserve ownership (10001:10001)
and private modes (0700 directory, 0600 database). Start production and
repeat checks. Keep the rollback copy until recovery is accepted.

## Limitations

This is an operator procedure, not an automated backup engine. The archive
checksum is not a per-object integrity audit. No automatic scheduling,
retention, encryption or live SQLite snapshot is implemented. A completed
restore drill is required before claiming recovery readiness.
