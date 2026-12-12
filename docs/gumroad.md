# Gumroad distribution v0.3

This optional workflow acts on one collection, one seller and one product.
Existing [wallpaper QA and Drive commands](wallpaper.md) are unchanged.
No background sync, bulk actions, public Drive links or automatic publication.
Tests use fake providers and HTTP transports only. **Live interoperability has
not been tested.** Obtain separate operator approval before pilot production,
any live transfer and publication.

## Capability review

Reviewed on 2026-12-12 against Gumroad's [official API reference](https://gumroad.com/api),
[official MCP overview](https://gumroad.com/mcp),
[assistant setup guide](https://gumroad.com/help/article/355-connect-ai-assistants-to-gumroad)
and the connected Gumroad MCP tool descriptions. The REST reference documents
the following v2 paths relative to https://api.gumroad.com/v2.

| Task | Official capability | Standalone Studio behavior |
| --- | --- | --- |
| Identity and inventory | GET /user, /products, /products/:id | Compare the seller ID, paginate the authenticated catalog, require ownership and exact product ID. Ignore remote page URLs. |
| Draft | POST /products defaults to immediate publication | Always send draft=true and native_type=digital. Check published=false and re-read. Block existing IDs and matching titles. |
| Metadata | PUT /products/:id, GET /categories | Send only name, HTML description, custom_summary, category path, tags, integer price, price_currency_type and customizable_price=false. Tags replace the whole list. Choose a documented category path manually. |
| Buyer ZIP | POST /files/presign, signed multipart PUTs, POST /files/complete, PUT /products/:id with files | Only a verified ZIP and a known empty files array. File updates replace the entire list. Confirm the product editor really is empty first. Missing backing objects can be omitted by GET. |
| Cover | POST /products/:product_id/covers fetches a publicly accessible URL | Manual editor upload of the approved cover. No URL ingestion or public hosting in Studio. |
| Verification | Product details include files, sizes and covers, without guaranteed original SHA-256 for both | Check metadata, counts and post-transfer ZIP name and size. Presence alone cannot satisfy provider integrity. Inspect and attest manually. |
| Publication | PUT /products/:id/enable exists | REST lacks the complete selling-readiness and byte-integrity evidence required here. The adapter disables publication. Use the manual checklist. |

The official MCP connector uses assistant-specific OAuth. It exposes
get_account (including selling_status), list_products, get_product,
create_draft_product, update_product, list_categories, list_files, add_file,
add_cover and publish_product. Its file URL mode requires public HTTPS for
binary content up to 250 MB. Text input is no substitute for the customer
archive. Connecting an assistant does not authorize this Go process. Studio
does not call MCP, borrow assistant tokens or use private browser endpoints.

## Setup and profile

Register your own application in Gumroad's developer settings. Authorize the
intended seller using Gumroad OAuth and a trusted external client. Request
`view_profile` for product and seller reads. Add `edit_products` only for
approved changes and file operations. Avoid broad account, sales and payout
access. Supply a short-lived or promptly revoked access token through
`PLOOS_GUMROAD_ACCESS_TOKEN` from a secret manager. Keep client secrets and
renewal outside Studio. Disable shell tracing. Never put credentials, signed
URLs or raw API responses in local profiles, logs, issues or archives.

Keep a private distribution JSON file outside the collection and repository.
Use a trusted 0700 data root and 0600 profile. This independent schema avoids
a circular dependency between the release hash and the v1/v2 gumroad.json
included in review checksums. Studio validates the original six files and
honors any existing product_id in gumroad.json. Its legacy USD draft fields
remain intact. The sidecar controls the intended commercial terms. Changing
these invalidates publication approval even without a new image build.

Example for a synthetic new collection, before visual QA

```json
{
  "schema_version": 1,
  "brand": "NORTH",
  "collection_id": "NORTH-PW-001",
  "account_id": "REPLACE_WITH_SELLER_ID",
  "product_id": "",
  "title": "Winter",
  "description": "<p>Two winter wallpapers for your phone.</p>",
  "summary": "Two portrait JPEGs and a personal license",
  "category": "design/ui-and-web/figma",
  "tags": ["winter", "wallpapers"],
  "price_minor": 599,
  "currency": "USD"
}
```

Choose an applicable current category from Gumroad before use (the sample
path only illustrates syntax). Set account_id from GET /user and verify the
seller in the editor. Use an existing product ID whenever one exists. Only a
genuinely new product may have an empty ID. Copy its observed ID into the
profile after creation. Remote strings are treated as data and never executed.
Use reviewed plain text or simple HTML without links or secrets. The title,
description, summary and category must be nonempty. Use 1–30 distinct tags,
a positive integer in the currency's smallest units and a three-letter
uppercase code supported by the seller. Studio checks syntax. Gumroad decides
which currencies are available. Review taxes, discounts, country pricing,
variants and rendered HTML separately. Use ordinary fixed-price digital
products without variants. Exact field comparisons include tag order and HTML.
Server normalization can require manual reconciliation.

## Commands and transitions

```sh
go build -o /tmp/studio ./cmd/ploos-asset-studio
data=./private
src=./Winter
profile=./private-settings/distribution.json
studio_gumroad() {
  action="$1"
  shift
  /tmp/studio gumroad "$action" --data "$data" --profile "$profile" "$@" "$src"
}
studio_gumroad status
studio_gumroad plan
studio_gumroad bind --dry-run
studio_gumroad bind --confirm CONFIRMATION_FROM_BIND
```

Status and plan only read. Status reports field matches, capabilities, binding
and pending operations without echoing seller data or remote content. Plan also
checks the pinned release once configured. A dry run of a specific action
prints an action-specific confirmation digest when that action is possible.
Review the exact profile and remote editor state before supplying that value.
For **every** write, replace the example placeholder with the fresh digest
from the same action. Never pipe confirmations into another command.

1. Run `bind` for an existing unpublished product whose title matches.
   For a new collection only, use `create` instead, first with `--dry-run`
   and then `--confirm DIGEST`. Check the whole catalog manually for renamed
   drafts before creation. The data root claims each seller/product pair for
   a single collection. Repeat creation fails closed.
2. To change an existing listing, inspect `status`, run `update --dry-run`
   and explicitly confirm `update`. A matching listing is a no-op. Published
   products are read-only. Prior visual QA is required before content leaves
   the workspace. Draft preparation may precede production.
3. Complete wallpaper visual QA and build the deterministic release. Add a
   top-level `release` object with only `digest` set to the wallpaper approval
   digest. Run `studio_gumroad artifacts` offline. Replace the release object
   with the returned JSON. It contains digest, zip and cover. Each reference
   has name and sha256. No arbitrary paths are accepted. Studio re-renders
   and verifies the review, its checksums and canonical archive before use.
4. Run `studio_gumroad handoff` offline for the checklist. If the file list
   is empty and transfer is separately authorized, preview and confirm
   `delivery`. Otherwise use the editor. `cover` reports manual handoff with
   this adapter. Never upload originals, receipts or review metadata.
5. Run `verify`. A nonzero manual result means independent verification is
   missing. After checking the buyer download and cover, preview and confirm
   `attest`. This records an operator statement separately from provider
   evidence. It cannot authorize publication.
6. With a future provider supporting both selling readiness and independently
   verified hashes, preview and confirm `approve`, then separately preview
   and confirm `publish`. The digest binds profile, price, release hashes,
   provider capabilities, account and remote snapshot. Any difference blocks
   use of stale approval. REST returns manual instructions instead. The fake
   provider tests exercise the full sequence. No implicit publish follows
   creation, transfer, verification, approval or retry.

## Threat model and recovery

Use an isolated trusted workspace and one operator. Keep other editors closed
during changes. Gumroad provides no atomic compare-and-set across these calls.
A concurrent external edit can race the final check. Reads retry at most
three times for transient transport, HTTP 429 or server failures. Writes have
one attempt. Ctrl-C cancels network requests. TLS redirects are disabled.
Only the official API receives OAuth. The adapter accepts provider-issued
multipart URLs only for the exact documented Gumroad S3 host, seller key,
filename, part and upload ID. These are private write grants documented to
expire after 15 minutes. They are never logged or persisted. No operator URL
is accepted. A changed host, chunk layout or incomplete response stops the
transfer. Resolve orphaned sessions through Gumroad support or the documented
files/abort process with separate authorization. Never retry completion blindly.

Private DATA/gumroad state includes seller and product bindings, snapshot
digests, pending intent, approval and timestamped receipts. Back it up.
A lost response, cancellation or post-write mismatch leaves a pending action.
Inspect status and the product editor before further action. If creation lost
its ID, locate the existing draft, set product_id and explicitly bind it.
Never rerun creation to discover the result. For other partial operations,
check what actually happened, then preview and confirm `reconcile`. This
records operator inspection and clears the pending lock without replaying a
write. Recheck status and plan. An unresolved create without any observable
product requires operator investigation with Gumroad support. Do not delete
state to bypass a conflict.

To roll back, revoke the token, stop distribution, and inspect the seller
dashboard. Only an authorized human should disable a published listing or
restore prior metadata and files, accounting for existing buyers. Studio
never automatically deletes, unpublishes or reverses remote operations.
There is no SQLite migration. Removing the new CLI leaves v1/v2 releases
and Drive records unchanged.

## Dark Tomorrow pilot checklist

- Keep brand CAC, collection CAC-PW-001, title Dark Tomorrow, USD 599 minor
  units and existing draft **ZYWL05RqeKFZfaKjb7WBhw==** at
  https://ploos.gumroad.com/l/seezkc. Ensure the expected account owns it.
  Use bind only. Never create a replacement.
- Confirm unpublished state, category, tags, description, summary, license
  and fixed pricing. Planned assets cannot pass the release gate.
- After separate production approval, inspect all twenty images and approve
  the ZIP. Compare the exact filename and SHA-256 with artifacts. Use the
  approved review's cover.jpg for the promotional cover. Check its SHA-256
  and visual appearance. Never expose a public Drive folder.
- Verify the buyer download against the local ZIP using sha256sum. Inspect
  the archive and cover in the editor. Record the operator attestation.
- Check email confirmation, payout setup and seller readiness. Obtain fresh
  human approval for the final snapshot. If anything changed, stop and
  repeat verification. Publish only through an authorized manual step.
  Recheck the product URL, price, content and published state afterward.
