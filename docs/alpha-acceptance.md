# Local alpha acceptance

Use a dedicated Linux test deployment, synthetic assets and a private data
directory. Record the exact candidate commit and image digest, host architecture,
test results and resource measurements. Do not publish real merchandise during
qualification.

## Installation

Clone the repository and check out the candidate commit. From its root:

```sh
mkdir -p data
sudo chown 10001:10001 data
sudo chmod 0700 data
read -rs -p 'Local studio password: ' PLOOS_ASSET_STUDIO_PASSWORD
echo
export PLOOS_ASSET_STUDIO_PASSWORD
docker compose up -d --build
docker compose ps
```

Open http://127.0.0.1:18095 and authenticate as local. Do not expose the
listener through a public reverse proxy. The commands assume Bash and a
dedicated test checkout.

Alternatively, manually dispatch the Container workflow on main. After
qualification and publication, record the GHCR development image digest.
Do not assume package visibility or publication success.

## Acceptance checklist

- Empty private directory initializes schema 8; restart preserves data.
- Import a synthetic PNG using the CLI with the service stopped; verify
  ownership and private modes before restarting.
- Browse the asset and thumbnail; create a listing draft.
- Import synthetic evidence (at most 64 KiB through the UI).
- Record commercial rights for the exact asset version, destination and territory.
- Create a channel profile with synthetic limits and a future review deadline.
- Validate and approve the exact listing and channel revisions.
- Download ZIP; inspect entries, original bytes and manifest checksums.
- Wrong territory, revoked rights, stale listing/channel revision and corrupt
  evidence must prevent download. Restore the synthetic fixture after testing.
- Verify unauthenticated and foreign Host/Origin requests are rejected.
- Record docker stats during import and export, including peak observations.
- Perform the isolated backup/restore drill in backup-restore.md.
- Record browser, operating system, candidate commit, image digest and all failures.

## Release decision

Mark each gate in alpha-qualification.md only after collecting evidence.
Automated container smoke tests do not replace manual browser and recovery
tests. Native ARM64 and target N150 performance remain separate checks.
Do not tag v0.1.0-alpha until the required gates pass or the owner explicitly
accepts a documented scope reduction.
