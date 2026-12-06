# Ploos Asset Studio — Project Charter

**Status:** proposed architecture (documentation only). Ploos Asset Studio is a standalone, self-hosted digital asset management and production workflow application. It must operate independently of Ploos Commerce and without an external AI subscription.

## Product goals

- Ingest and organize original image files and other creative assets for AI creators, designers and print-on-demand sellers.
- Preserve provenance: source, model/tool when known, prompt reference, creation date, creator, source file hash and transformations.
- Record commercial-use rights and evidence, including review status, before an asset can be marked approved for a specific publication channel. A record is not legal clearance by itself.
- Manage brands, collections, versioned originals, derivatives, review and exports.
- Provide a usable local interface and a documented API suitable for later integrations.

## MVP scope (build in small, testable slices)

1. Go modular monolith with CLI and REST API.
2. SQLite metadata persistence with schema migrations, database constraints and tests; local filesystem for assets.
3. Secure file import: controlled upload size, streaming SHA-256, content inspection, filename normalization, path traversal and decompression safeguards, atomic writes and deduplication without deleting distinct metadata records.
4. Metadata, tags, brands, collections, prompt references and version lineage.
5. Rights documentation and explicit human approval gates (unknown rights => no export-for-publication).
6. Thumbnail and preview generation, read-only library search and filtering.
7. Simple responsive web UI; one local owner for MVP, authentication required before any remote exposure.
8. Docker Compose install with persisted `/data` and documented backup/restore.

**Out of scope for MVP:** provider uploads, automatic publication, orders, image generation, cloud AI tagging, semantic similarity, multi-tenant SaaS, billed features, direct public exposure and mandatory Ploos integrations.

## Technology & deployment

- **Backend:** Go, modular monolith; dependency-light.
- **Metadata:** SQLite (WAL only when appropriate, reliable filesystem), migrations and robust backup procedures.
- **Storage:** private filesystem, immutable original object versions, derivative lineage and SHA-256 checksums; consider S3 later.
- **Frontend:** SvelteKit is a candidate. Prefer built static UI served by Go where practical so production needs one container, not an always-running Node service.
- **Images:** start with safe, bounded Go decoders for supported formats and isolated thumbnail generation. Consider libvips later if measured needs warrant the extra native dependency.
- **Container:** multi-stage build, non-root runtime, Alpine when compatible; linux/amd64 and linux/arm64 validated in CI before advertised.
- **Operations:** Docker Compose with volume, readiness/health endpoints, resource limits, explicit backup and upgrade procedure, no default public port binding. Caddy optional; Ploos Deploy/Ploos Edge integrations later.
- **License:** MIT proposed, pending explicit addition of LICENSE and review of third-party dependencies.

## Architecture boundaries

```text
Web UI / CLI / REST API
           |
      Go service
   |       |      |
 SQLite  Assets  Export/Preview
   |       |
  /data/metadata.db, /data/assets

Ploos Commerce  --(future documented API, no shared DB)--> Asset Studio
```

Asset Studio owns creative files, prompts, provenance, rights review, versions and export records. Commerce owns SKUs, pricing, sales channels and orders. Integration uses authenticated, versioned APIs and explicit export permissions; **no shared database**.

## Security & privacy

- Public Git must contain only synthetic fixtures; no commercial artwork, prompts with sensitive details, private evidence, customer information or credentials.
- Default bind to loopback only. Remote access requires authentication, transport security and access controls; do not treat a reverse proxy as authorization.
- Apply MIME/content validation, upload size and pixel limits, malicious SVG controls, path restrictions and quotas before real file ingestion.
- Rights status is `unknown` until reviewed; neither tool output nor generated images are presumed exclusive or automatically safe to resell.
- No telemetry or third-party network calls by default. Audit decisions and publication exports.

## Milestones / pull requests

1. **#1 Charter and architecture** (this PR).
2. Commercial rights policy and provenance model.
3. Go foundation with CLI and HTTP health endpoints.
4. CI, tests and static analysis.
5. Versioned asset metadata schema.
6. SQLite storage, migrations and repository tests.
7. Import, hashing and durable original storage.
8. Brands, collections, prompts and rights workflows.
9. Search, previews and initial web UI.
10. Docker Compose, backup and end-to-end qualification.

Milestone numbering may change as implementation progresses. Keep each PR independently reviewable and runnable.

## Definition of done for an MVP

A user can start a local container, add an image, attach source and rights evidence, find it in a browser, review it, generate a preview/export, and restore everything from backup. Automated tests cover failures, limits, migrations, rights gates and data integrity. All external integrations are optional.
