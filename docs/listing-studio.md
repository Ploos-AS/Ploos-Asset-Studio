# Listing Studio

An integrated Asset Studio module for preparing localized commercial listing metadata, independent of Commerce and optional AI providers.

## MVP
- Versioned listing drafts linked to immutable asset versions, brand, destination and locale.
- Title, description, ordered tags, source language, translation relationships, author and review state.
- Configurable channel profiles: character limits, tag limits, counting rules, required fields, supported locales, policy source and verification date. Unknown or stale rules must be flagged; never claim channel compliance without verification.
- Brand profiles: tone, audience, languages, preferred and excluded keywords.
- Manual editor, optional AI-assisted image description and metadata suggestions, translation, validation, human approval and clipboard/JSON export.
- Initial channel targets: Spreadshop, Fourthwall, Printify and Ploos Commerce. No automatic publishing.
- Optional AI provider interface including Ploos AI Gateway, OpenAI-compatible APIs and local models. Additional providers may be added independently. Explicit consent before sending private assets or prompts externally; no credentials in manifests. Manual operation remains fully supported.

## Workflow
Import asset, select brand and channel, draft metadata, translate, validate, review and export. AI output is untrusted draft content. Reject irrelevant tags, unsupported claims and misleading trademark associations. Review translations separately. Editing approved metadata invalidates listing approval. Listing approval never substitutes for asset rights approval; commercial export must enforce both gates.

## Later
Bulk generation, reusable keyword libraries, CSV exports, additional channel profiles and authenticated Commerce integration. Commerce retains product, price, order and publication ownership.

## Example
Synthetic golf mascot for Backswing: Norwegian title, description and golf-related tags. A user-observed Spreadshop form shows title maximum 50, description maximum 200, recommended 130–160 and maximum 25 tags. These are illustrative observations, not verified universal or permanent channel rules.

## Acceptance
Manual operation without network; channel-specific validation; locale-specific drafts; duplicate tag detection; human review; no commercial export with unknown asset rights; private evidence excluded from export; explicit opt-in for external AI; synthetic public fixtures only.

Implementation follows storage and asset foundations. MVP scope includes manual editing, channel profiles, optional AI generation, translation and clipboard export. Bulk workflows and automated publishing are not MVP requirements.
