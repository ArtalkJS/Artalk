# Docker

Artalk provides official Docker images for the Artalk server. Image versions on [Docker Hub](https://hub.docker.com/r/artalk/artalk-go) match the [GitHub Releases](https://github.com/ArtalkJS/Artalk/releases).

## Pull the Image

```bash
docker pull artalk/artalk-go
```

## Create the Container

::: tip

Use Docker Compose for easier updates and volume management. Follow the steps in [Deployment](../deploy.md#docker-compose).

:::

## Generate the Configuration File

```bash
docker run -it -v $(pwd)/data:/data --rm artalk/artalk-go gen config data/artalk.yml
```

## Restart

After you edit the configuration file, restart the container to apply the changes:

```bash
# Docker Compose
docker-compose restart

# Docker
docker restart artalk
```

## Stop

```bash
# Docker Compose
docker-compose stop

# Docker
docker stop artalk
```

## Upgrade

Remove the old container, pull the latest image, and start a new container.

### Docker Compose

```bash
docker-compose down
docker-compose pull
docker-compose up -d
```

### Docker

```bash
docker stop artalk
docker rm artalk
docker pull artalk/artalk-go
```

::: tip
Before upgrading, read [CHANGELOG.md](https://github.com/ArtalkJS/Artalk/blob/master/CHANGELOG.md) for breaking changes.
:::

## Nightly Image

The `nightly` tag builds automatically every day from the latest repository commits for testing:

```bash
docker pull artalk/artalk-go:nightly
```

## Specific Versions

Every repository release tag publishes a matching Docker image. Pull a specific version by tag:

```bash
docker pull artalk/artalk-go:<version>
```

## Open a Shell in the Container

```bash
# Docker Compose
docker-compose exec artalk bash

# Docker
docker exec -it artalk bash
```

## Platform Support

The Docker image supports `x86` and `arm64` architectures. For other architectures, download a prebuilt archive and follow [Binary Deployment](../deploy.md#binary).
