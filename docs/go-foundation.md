# Go foundation

Go 1.23 minimum; use a maintained toolchain. Run `go test ./...`, `go vet ./...`, `go run ./cmd/ploos-asset-studio version` or `go run ./cmd/ploos-asset-studio serve`. Default address 127.0.0.1:8080; override via PLOOS_ASSET_STUDIO_ADDR with a numeric loopback address only. GET /healthz and /readyz report process-level status only; storage readiness will be added with SQLite. Container networking and authentication are deferred. No asset ingestion, database or external calls.
