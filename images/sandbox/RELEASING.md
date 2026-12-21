# Releasing the sandbox image

The Axernel sandbox image includes the supervisor, Pi and Strands. To publish a release, select a build from `main` and assign it a version tag.

## Prepare the release

1. Review the changes since the previous release.
2. Open [Build sandbox image](https://github.com/axernel-labs/Axernel/actions/workflows/sandbox-image.yml) and select a successful build on `main`.
3. Copy the **Source commit** SHA from the build summary.
4. Open [Release sandbox image](https://github.com/axernel-labs/Axernel/actions/workflows/release-sandbox-image.yml) and select **Run workflow**.
5. Select `main`, enter the new version and the commit SHA, and run the workflow.

Use [Semantic Versioning](https://semver.org/) with a `v` prefix. Choose a version higher than the previous release.

| Release | Example |
|---|---|
| Patch | `v0.3.1` |
| Minor | `v0.4.0` |
| Major | `v1.0.0` |
| Release candidate | `v1.0.0-rc1` |

The workflow opens a pull request with the version in `images/sandbox/VERSION` and the image digest in `images/sandbox/DIGEST`.

If GitHub requests approval for checks on a pull request opened by the workflow, review the changes and select **Approve workflows to run**.

## Publish the image

Check that the digest in the pull request matches the **Digest** in the build summary. Merge the pull request once the checks pass.

The workflow tags the selected image on Quay and verifies that the tag points to the expected digest.

To verify the release, check out the merged commit and run the following commands from the repository root.

```sh
version=$(cat images/sandbox/VERSION)
docker buildx imagetools inspect "quay.io/axernel-labs/axernel-sb:$version"
```

Compare the digest at the top of the output with `images/sandbox/DIGEST`. Check that the image includes both `linux/amd64` and `linux/arm64`.

## Update the default environment

After publication, the workflow opens a separate pull request to update the `default` image in [environments.yaml](../../deploy/config/environments.yaml). It skips this step if the environment already uses the published digest.

Review and merge the update before releasing a backend that depends on the new sandbox image.

## Failed releases

For transient failures, rerun the failed jobs in GitHub Actions.

If the release tag already points to the expected digest, the workflow continues. If it points to a different digest, the workflow stops. Choose a new version and prepare the release again.

Do not move or delete a published release tag.
