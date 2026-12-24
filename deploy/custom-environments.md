# Custom environments

To add tools to an agent’s sandbox, extend the Axernel sandbox image and register the new image as a project or platform environment. This example installs Git, jq and Python 3.

## Build the image

Create a `Dockerfile` in an empty directory. This example uses version `v0.3.3` of the Axernel sandbox image.

```dockerfile
FROM quay.io/axernel-labs/axernel-sb:v0.3.3

RUN apt-get update \
    && apt-get install -y --no-install-recommends git jq python3 \
    && rm -rf /var/lib/apt/lists/*
```

The base image includes the supervisor, Pi and Strands. Keep its `ENTRYPOINT` and `CMD` so Axernel can start the supervisor.

From the same directory, build the image and verify that the sandbox user can run each tool.

```sh
docker build -t axernel-development:v1 .

docker run --rm --user runner --entrypoint sh axernel-development:v1 \
  -ec 'git --version && jq --version && python3 --version'
```

If your Docker compute provider uses the same Docker daemon, skip to [Create the environment](#create-the-environment).

## Publish the image

Build the image for the architectures your compute provider supports and push it to a registry the provider can access. Replace `registry.example.com/team` with your registry and namespace.

```sh
IMAGE=registry.example.com/team/axernel-development

docker buildx build --platform linux/amd64,linux/arm64 \
  --tag "$IMAGE:v1" --push .

docker buildx imagetools inspect "$IMAGE:v1"
```

Use the digest at the top of the output to identify the build, for example `registry.example.com/team/axernel-development@sha256:<digest>`.

For [Modal](README.md#run-sandboxes-on-modal), use a public registry and include `linux/amd64` in the build.

## Create the environment

To use the image in one project, create a project environment in the console. To make it available to all projects, [add a platform environment](#platform-environment).

### Project environment

1. In the console, open your project and select **Environments → New environment**.
2. Set **Name** to `development`.
3. For **Image**, enter `axernel-development:v1` for a local build or the registry image reference with its digest.
4. Under **Tools**, select **Add tool**. Enter `jq` for **Name** and `Filter and format JSON` for **What it is for**.
5. Select **Create environment**.

The **Tools** list tells the agent which commands are available. It does not install packages.

### Platform environment

Add the following entry under `environments` in [deploy/config/environments.yaml](config/environments.yaml), alongside `default`. If you published the image, replace `axernel-development:v1` with the registry image reference and digest.

```yaml
  - name: development
    description: Development environment with Git, jq and Python 3
    spec:
      image: axernel-development:v1
      resources:
        cpu: 2
        memoryMiB: 2048
      tools:
        - name: jq
          description: Filter and format JSON
```

Axernel reads the file when the backend starts. If you use Docker Compose, restart the backend from the Axernel repository root.

```sh
docker compose -f deploy/compose.yaml restart backend
```

## Use the environment

Create or edit an agent. In **Advanced**, select `development` under **Environment**, choose the version and save the agent.

To update the tools, rebuild the image with a new tag. For a project environment, save the new tag or digest in the console. For a platform environment, update `spec.image` in `environments.yaml` and restart the backend. Axernel creates a new environment version.

To use that version, select it in the agent editor, save the agent and start a new session. Existing sessions keep their original agent version.
