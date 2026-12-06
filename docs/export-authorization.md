# Commercial export authorization

The repository preflight resolves the latest listing and selected channel profile revisions, the last listing decision, the exact asset version and digest, and the last rights decision for use commercial, destination and explicit territory. A valid evidence metadata record captured no later than the rights review is required. Missing or invalid records deny authorization.

The channel ID must be selected from an authoritative channel mapping before release. The preflight does not establish that mapping, verify evidence document bytes, verify original image bytes, or provide a consistent transaction snapshot across concurrent changes. It is not a durable permit. No export endpoint is enabled by this change. Before enabling release, implement consistent authorization and publication semantics, byte verification, evidence integrity and integration tests. Never expose private evidence or prompts in export bundles.

Commercial rights assessments are human decisions, not legal determinations by the software.
