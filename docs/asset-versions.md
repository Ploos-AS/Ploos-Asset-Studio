# Asset versions

Repository AppendVersion validates the complete manifest, preserves existing versions and uses optimistic compare-and-swap to prevent lost updates. Parents must already exist; branches are allowed. Duplicate version IDs are rejected. This is a metadata-only primitive: callers must validate and persist the referenced blob before append. External derivative CLI, operation provenance fields, blob reconciliation and rights review integration remain follow-up work. No existing version is overwritten or deleted.
