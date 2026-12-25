# TypeScript SDK Release Process

## Overview

The Axernel TypeScript SDK is published to [npm](https://www.npmjs.com/package/axernel). Releases are managed independently of the Axernel server and other SDKs.

The following instructions use `0.2.1` as an example.

## Prepare a release

### Update the SDK version

1. Check out the latest `main` branch and create a release branch.

   ```sh
   git switch main
   git pull --ff-only
   git switch -c release/typescript-sdk-v0.2.1
   ```

2. From the repository root, update the version.

   ```sh
   cd sdk/typescript
   npm version 0.2.1 --no-git-tag-version
   ```

   The release workflow creates the Git tag after publishing the package.

3. Review the changes.

   ```sh
   git diff -- package.json
   ```

### Submit a pull request

Commit the version change and push the branch.

```sh
git add package.json
git commit -m "Release TypeScript SDK v0.2.1"
git push -u origin release/typescript-sdk-v0.2.1
```

Open a pull request against `main`. Verify that all required checks pass before merging.

## Publish the release

Merging the pull request triggers the [Release TypeScript SDK](../../.github/workflows/release-typescript-sdk.yml) workflow.

1. Validates the version and builds the package.
2. Publishes the package to npm under the `latest` tag.
3. Installs the published package and verifies that the SDK can be imported.
4. Creates the Git tag `sdk/typescript/v0.2.1`.
5. Creates a GitHub release and attaches the package archive.

## Verify the release

Check that the release is available on [npm](https://www.npmjs.com/package/axernel) and [GitHub](https://github.com/axernel-labs/Axernel/releases).

Verify the published version.

```sh
npm view axernel@0.2.1 version
```

The command should print `0.2.1`.

Check the distribution tags.

```sh
npm dist-tag ls axernel
```

The `latest` tag should point to the new stable release.

## Release candidates

Follow the same process, using the `-rc.N` suffix.

```sh
npm version 0.3.0-rc.1 --no-git-tag-version
```

The workflow publishes release candidates under the `next` distribution tag and marks the GitHub release as a pre-release.

Install the most recent release candidate with the `next` tag.

```sh
npm install axernel@next
```

Publishing a release candidate leaves the `latest` tag unchanged.

## Recover from a failed release

Re-run the failed jobs from GitHub Actions.

If the version already exists on npm, the workflow verifies that the published archive matches the build. A mismatch causes the workflow to fail.

If the release requires a code change, submit the fix and prepare a new version. Do not move or delete a published tag.
