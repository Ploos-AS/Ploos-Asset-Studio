# SQLite storage foundation

Migration v1 creates an asset manifest table with unique IDs and JSON validation. Migration is transactional and rejects unsupported schema versions. The database pool is limited to one connection.

This slice intentionally accepts a caller-owned database/sql pool. The proposed driver is modernc.org/sqlite (CGO-free). Driver version selection, go.mod/go.sum resolution, real SQLite integration tests, filesystem permissions, startup wiring and readiness are required in the next slice before use. No database is opened by the CLI yet. No persistence claims until integration tests pass. Do not use this migration against an unrelated database.
