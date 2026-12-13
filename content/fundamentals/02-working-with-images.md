# Working with Images

## Learning Objectives

By the end of this lesson, you should be able to:

- Explain what a container image contains.
- Download an image from a registry.
- List and inspect local images.
- Remove an image when it is no longer needed.

## 1. What Is an Image?

A Docker image is a packaged, read-only template used to create containers. It is commonly built from a series of filesystem layers.

Images are identified by a repository name and usually a tag, for example:

```text
nginx:alpine
```

Here, `nginx` is the repository and `alpine` is the tag. A tag is a human-readable reference to an image version or variant. If you omit a tag, Docker generally uses `latest`, but relying on `latest` can make builds less predictable.

## 2. Registries

A registry stores and distributes container images. Docker Hub is a commonly used public registry.

You can download an image with `docker pull`:

```bash
docker pull nginx:alpine
```

This downloads the image layers that are not already available locally.

## 3. List Local Images

```bash
docker images
```

The output includes repository, tag, image ID, creation information, and size.

You can also use:

```bash
docker image ls
```

The two commands provide the same basic listing.

## 4. Inspect an Image

```bash
docker image inspect nginx:alpine
```

Inspection returns detailed JSON metadata, including configuration, architecture, operating system, and layer-related information.

To print only selected information, you can use Go-template formatting:

```bash
docker image inspect --format '{{.Os}}/{{.Architecture}}' nginx:alpine
```

## 5. Remove an Image

```bash
docker image rm nginx:alpine
```

Docker may refuse to remove an image if a container still references it. Remove only images you intentionally downloaded for practice and that are not needed by other containers.

Avoid broad cleanup commands such as `docker system prune` while learning: they can remove resources beyond the current lesson.

## Challenge

1. Download the `nginx:alpine` image.
2. List local images and locate `nginx:alpine`.
3. Inspect the image.
4. Identify its operating system and architecture.

Do not remove the image yet; the next lesson will use it to create a container.

## Hint

Use these commands in order:

```bash
docker pull nginx:alpine
docker image ls
docker image inspect nginx:alpine
```

For a concise OS and architecture result:

```bash
docker image inspect --format '{{.Os}}/{{.Architecture}}' nginx:alpine
```

## Key Takeaways

- Images are read-only templates for containers.
- Registries distribute images.
- `docker pull` downloads an image.
- `docker image ls` lists local images.
- `docker image inspect` reveals image metadata.
