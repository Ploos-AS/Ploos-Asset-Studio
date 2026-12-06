# SQLite storage foundation

Migration v1 creates an asset manifest table with unique IDs and JSON validation. Migration is transactional and rejects unsupported schema versions. The database pool is limited to one connection.

`storage.Initialize` migrates a caller-owned `database/sql` pool opened against a private database dedicated to Asset Studio. The [SQLite integration tests](sqlite-integration.md) exercise migration and on-disk persistence with a CGO-free driver. Opening and closing the database, configuring filesystem permissions, and wiring the CLI startup and readiness checks remain caller responsibilities.
