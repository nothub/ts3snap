# Build

## Local

To build binaries, run:

```sh
goreleaser build --clean --snapshot
```

To build a local snapshot release, run:

```sh
goreleaser release --clean --snapshot
```

## Test

Unit tests:

```sh
go test ./...
```

End-to-end tests start TeamSpeak servers in Docker, so they need a running
Docker daemon:

```sh
cd e2e && go test -tags e2e -parallel 4 ./...
```

## Publish

To build and publish a full release, push a semver tag (with `v` prefix) to the `trunk` branch on GitHub.
