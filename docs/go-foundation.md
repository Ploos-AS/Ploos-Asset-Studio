# Go foundation

Use an up-to-date Go 1.26 or newer toolchain. Run `go test ./...`, `go vet ./...`, `go run ./cmd/ploos-asset-studio version` or `go run ./cmd/ploos-asset-studio serve`. The default address is `127.0.0.1:8080`. Override it with a numeric loopback address in `PLOOS_ASSET_STUDIO_ADDR`.

`GET /healthz` and `GET /readyz` report process-level status. The CLI does not open a database. See the [SQLite integration tests](sqlite-integration.md) for storage verification. Container networking, authentication, and asset ingestion are deferred.
