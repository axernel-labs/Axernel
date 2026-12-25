# Python SDK Release Process

## Overview

The Axernel Python SDK is published to [PyPI](https://pypi.org/project/axernel/). Releases are managed independently of the Axernel server and other SDKs.

The following instructions use `0.2.1` as an example.

## Prepare a release

### Update the SDK version

1. Check out the latest `main` branch and create a release branch.

   ```sh
   git switch main
   git pull --ff-only
   git switch -c release/python-sdk-v0.2.1
   ```

2. From the repository root, update the version using [uv](https://docs.astral.sh/uv/).

   ```sh
   cd sdk/python
   uv version 0.2.1
   ```

   This updates `pyproject.toml` and `uv.lock`.

3. Review the changes.

   ```sh
   git diff -- pyproject.toml uv.lock
   ```

### Submit a pull request

Commit the version change and push the branch.

```sh
git add pyproject.toml uv.lock
git commit -m "Release Python SDK v0.2.1"
git push -u origin release/python-sdk-v0.2.1
```

Open a pull request against `main`. Verify that all required checks pass before merging.

## Publish the release

Merging the pull request triggers the [Release Python SDK](../../.github/workflows/release-python-sdk.yml) workflow.

1. Validates the version and builds the wheel and source distribution.
2. Publishes both distributions to PyPI.
3. Installs the published package and verifies that the SDK can be imported.
4. Creates the Git tag `sdk/python/v0.2.1`.
5. Creates a GitHub release and attaches both distributions.

## Verify the release

Check that the release is available on [PyPI](https://pypi.org/project/axernel/) and [GitHub](https://github.com/axernel-labs/Axernel/releases).

Install the published version in an isolated environment.

```sh
uv run --isolated --no-project --no-cache \
  --with "axernel==0.2.1" \
  python -c "from importlib.metadata import version; print(version('axernel'))"
```

The command should print `0.2.1`.

## Release candidates

Follow the same process, using the `rcN` suffix.

```sh
uv version 0.3.0rc1
```

The workflow creates the tag `sdk/python/v0.3.0rc1` and marks the GitHub release as a pre-release.

## Recover from a failed release

Re-run the failed jobs from GitHub Actions.

If a distribution has already been published, the workflow skips the upload when the file contents match.

If the release requires a code change, submit the fix and prepare a new version. Do not move or delete a published tag.
