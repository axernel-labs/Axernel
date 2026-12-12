# Release process

## Preparing a release

1. Review the changes since the previous release.
2. Update `sdk/go/VERSION` with the new version.
3. Open a pull request titled `Release Go SDK vX.Y.Z`.
4. Verify that all CI checks pass before merging.

Versions follow [Semantic Versioning](https://semver.org/) and include the `v` prefix.

| Release | Example |
|---|---|
| Patch | `v0.1.1` |
| Minor | `v0.2.0` |
| Major | `v1.0.0` |
| Release candidate | `v1.0.0-rc.1` |

## Publishing

Merging the version change into `main` triggers the [Release Go SDK](../../.github/workflows/release-go-sdk.yml) workflow.

The workflow:

1. Builds and tests the SDK.
2. Creates an annotated Git tag (`sdk/go/vX.Y.Z`).
3. Installs the published module and compiles the quickstart.
4. Publishes a GitHub Release.

Pre-release versions are marked as such on GitHub.

## Failed releases

For transient failures, re-run the failed jobs from GitHub Actions.

If the tag already exists, the workflow verifies that it points to the release commit before proceeding.

Do not move or delete a published tag. If a release requires a code change, publish a new version.

## Updating the SDK dependency

To update the SDK version used by the server and CLI, run the following from the repository root.

```sh
(
    set -e
    export GOWORK=off
    go get github.com/axernel-labs/axernel/sdk/go@v0.1.0
    go mod tidy
    go build ./...
    go test ./...
)
```

Replace `v0.1.0` with the desired version.

Verify the workspace build and tests.

```sh
go build ./... ./sdk/go/...
go test ./... ./sdk/go/...
```

Submit the dependency changes in a separate pull request.
