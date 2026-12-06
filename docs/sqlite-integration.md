# SQLite integration qualification

Dependency resolution is blocked in the authoring environment by unavailable network access. Do not merge as completed SQLite integration until the following commands have succeeded on a network-enabled checkout of this branch and the resulting go.mod and go.sum are committed:

    go get modernc.org/sqlite@v1.34.5
    go mod tidy
    go test -tags sqliteintegration ./internal/storage
    go test -race ./...
    go vet ./...
    go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 -tags sqliteintegration ./...

The proposed driver version is a candidate, not a verified current secure release. Review compatibility and vulnerabilities before accepting it. The temporary build tag isolates the unresolved dependency; remove it and run integration tests in default CI once dependencies are resolved. Runtime database opening and repository operations remain separate work.
