# Go SDK Release Process

## Overview

The Axernel Go SDK is a Go module published under `github.com/axernel-labs/axernel/sdk/go`. Releases are managed independently of the Axernel server and other SDKs.

The following instructions use `v0.2.1` as an example.

## Prepare a release

### Update the SDK version

1. Check out the latest `main` branch and create a release branch.

   ```sh
   git switch main
   git pull --ff-only
   git switch -c release/go-sdk-v0.2.1
   ```

2. From the repository root, update the version.

   ```sh
   cd sdk/go
   printf '%s\n' v0.2.1 > VERSION
   ```

   Use [Semantic Versioning](https://semver.org/) and include the `v` prefix in `VERSION`.

3. Review the changes.

   ```sh
   git diff -- VERSION
   ```

### Submit a pull request

Commit the version change and push the branch.

```sh
git add VERSION
git commit -m "Release Go SDK v0.2.1"
git push -u origin release/go-sdk-v0.2.1
```

Open a pull request against `main`. Verify that all required checks pass before merging.

## Publish the release

Merging the pull request triggers the [Release Go SDK](../../.github/workflows/release-go-sdk.yml) workflow.

1. Validates the version against the module path and runs the SDK checks.
2. Creates the annotated Git tag `sdk/go/v0.2.1`.
3. Installs the published module and builds the quickstart.
4. Creates a GitHub release.

## Verify the release

Check the tag on [GitHub](https://github.com/axernel-labs/Axernel/releases). Install the SDK in a new Go module and build the [quickstart](examples/quickstart/main.go).

```sh
(
    set -e
    export GOWORK=off
    cd "$(mktemp -d)"
    go mod init example.com/sdk-check
    go get github.com/axernel-labs/axernel/sdk/go@v0.2.1
    go build github.com/axernel-labs/axernel/sdk/go/examples/quickstart
)
```

## Release candidates

Follow the same process, using the `-rc.N` suffix in `sdk/go/VERSION`.

```sh
printf '%s\n' v0.3.0-rc.1 > VERSION
```

The workflow creates the tag `sdk/go/v0.3.0-rc.1` and marks the GitHub release as a pre-release.

## Recover from a failed release

Re-run the failed jobs from GitHub Actions.

If the tag already exists, the workflow verifies that it points to the release commit before proceeding.

If the release requires a code change, submit the fix and prepare a new version. Do not move or delete a published tag.

## Update the server and CLI

After the release, update the SDK dependency in a separate pull request. Run the following commands from the repository root.

```sh
(
    set -e
    export GOWORK=off
    go get github.com/axernel-labs/axernel/sdk/go@v0.2.1
    go mod tidy
    go build ./...
    go test ./...
)
```

Verify the workspace build and tests.

```sh
go build ./... ./sdk/go/...
go test ./... ./sdk/go/...
```
