# Commercial rights and provenance policy

Normative product requirements; not legal advice or an implementation.

## Provenance
Each asset version records stable ID, parent version, SHA-256, source type (AI-generated, human-created, imported, mixed, unknown), creator, source tool/model/version when known, creation/import timestamps, prompt and input references, original object reference, and transformation history (human or automated, actor, date, description). Unknown values remain explicit; never fabricate metadata.

## Rights evidence
Record rights holder where known, license identifier, terms URL, dated evidence snapshot/reference and checksum, applicable account/plan where relevant, acquisition date, attribution obligations, permitted uses, restrictions, territory, expiration, third-party inputs (fonts, stock, reference images), trademark/personality review and reviewer notes. Store evidence privately. Preserve historical terms and reviews; append new evidence rather than overwriting. Do not store credentials.

AI tools including ChatGPT, Canva, Ideogram and Recraft are candidate sources, not automatically approved licenses. Verify actual applicable terms at creation and publication. Commercial permission does not establish copyrightability, exclusivity or third-party clearance. Nonprofit-only licenses must not be assumed valid for commercial work.

## Review and gates
Separate rights assessment (unknown, pending, permitted, restricted, prohibited) from review decision (pending, approved, rejected, revoked). Approval is bound to immutable asset version, intended use, destination, territory where applicable, evidence revision, reviewer and timestamp. New derivatives or changed evidence require review; expired or revoked approvals block publication exports. Archive/import and private previews remain available regardless of rights status. No automatic approval from AI classification or tool name.

## Export and integration
Distinguish private working exports from commercial publication exports. Enforce commercial gates server-side and in CLI; fail closed for missing or inconsistent records. Export manifests include asset version, checksum, approved use and review reference; private evidence and prompts are excluded by default. Commerce consumes approved version references via future authenticated API; no shared database. Revocation must be visible to consumers; do not imply automatic removal of already published products.

## Audit and privacy
Append review decisions, evidence changes, transformations and publication export events with actor and UTC timestamp. Restrict evidence access; support backup, restoration and portable metadata export. Public repository contains synthetic fixtures only. No automatic external license checks or provider uploads in MVP.

## Acceptance criteria for later implementation
Tests cover unknown rights, missing evidence, permitted private archive, prohibited commercial export, version changes, channel-specific approval, expiration, revocation, evidence history and privacy-safe export. Verify actual provider terms separately before real publication.
