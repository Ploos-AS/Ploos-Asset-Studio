# Asset library core

Repository accepts an initialized caller-owned SQLite pool. Create validates manifests and rejects duplicate IDs; Get validates stored identity and metadata; List uses bounded ID cursor pagination. No overwrite or deletion API yet. File storage, immutable version append, runtime database opening, readiness and rights gates are follow-up work. No public HTTP endpoints or commercial export.
