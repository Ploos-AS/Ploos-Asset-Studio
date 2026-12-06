# SQLite integration

The storage integration tests use [modernc.org/sqlite v1.64.0](https://pkg.go.dev/modernc.org/sqlite@v1.64.0), which embeds SQLite 3.54.1 and supports CGO-free builds on Linux AMD64 and ARM64. The dependency requires Go 1.26 or later.

CI runs the integration tests as part of the regular race suite and runs them again with CGO disabled. It compiles the integration test binary and the CLI with CGO disabled for both Linux architectures. The vulnerability scan includes test imports so it examines the SQLite driver.

Run the checks from the repository root with an up-to-date Go 1.26 toolchain and a C compiler for the race detector.

```sh
gofmt -l cmd internal
go vet ./...
go test -race -cover ./...
CGO_ENABLED=0 go test ./internal/storage
go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 -test ./...
```

The tests use a temporary on-disk database. They verify that migration is safe to repeat with existing data, the manifest survives closing and reopening the database, duplicate IDs and invalid JSON fail their respective constraints, and an unsupported schema version is rejected and preserved.

See [SQLite storage foundation](sqlite-storage.md) for the storage API and its current scope.
