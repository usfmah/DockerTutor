# Docker Volumes

## Learning Objectives

By the end of this lesson, you should be able to:

- Explain why container storage is not always suitable for persistent data.
- Create and inspect a named volume.
- Mount a volume into a container.
- Verify that data survives container removal.

## 1. The Container Writable Layer

A container has a writable layer on top of its image layers. Data written only to this layer belongs to that container's lifecycle.

If you remove the container, data stored only in its writable layer is removed with it.

For data that must outlive a container, use persistent storage such as a Docker volume or a bind mount.

## 2. Named Volumes

A named volume is managed by Docker. Docker controls where its data is stored on the host.

Create one:

```bash
docker volume create dockertutor-data
```

List volumes:

```bash
docker volume ls
```

Inspect a volume:

```bash
docker volume inspect dockertutor-data
```

## 3. Mount a Volume

Use `-v VOLUME_NAME:CONTAINER_PATH` to mount a named volume:

```bash
docker run -d \
  --name dockertutor-volume-demo \
  -v dockertutor-data:/data \
  alpine \
  sh -c "while true; do sleep 3600; done"
```

The named volume `dockertutor-data` is mounted at `/data` inside the container.

Write a file into the mounted volume:

```bash
docker exec dockertutor-volume-demo sh -c "echo 'DockerTutor data' > /data/note.txt"
```

Read it:

```bash
docker exec dockertutor-volume-demo cat /data/note.txt
```

## 4. Verify Persistence

Remove the demo container:

```bash
docker rm -f dockertutor-volume-demo
```

Create another container using the same volume:

```bash
docker run --rm \
  -v dockertutor-data:/data \
  alpine \
  cat /data/note.txt
```

The file should still exist because it was stored in the named volume, not only in the first container's writable layer.

## 5. Bind Mounts

A bind mount connects a specific path on the host to a path inside the container.

Example:

```bash
docker run --rm \
  -v "$PWD/site:/usr/share/nginx/html:ro" \
  -p 8080:80 \
  nginx:alpine
```

The host directory `site` is mounted read-only (`ro`) into the container. Bind mounts are useful when you want a container to access files in a specific host directory, such as source code during development.

## Challenge

1. Create a named volume called `dockertutor-data`.
2. Start an Alpine container and mount the volume at `/data`.
3. Write a file named `note.txt` into `/data`.
4. Remove the demo container.
5. Start a new temporary Alpine container with the same volume and print the file.

The file should still contain `DockerTutor data`.

## Hint

The important relationship is:

```text
named volume  --->  /data inside the container
```

Use `docker volume create`, `-v dockertutor-data:/data`, and `docker exec` to write and read the file.

## Cleanup

After verifying persistence, you may remove only the resources created by this challenge:

```bash
docker volume rm dockertutor-data
```

Make sure no container is still using the volume. Never remove a volume you did not create for this lesson.

## Key Takeaways

- A container's writable layer is tied to that container.
- Named volumes are managed by Docker and can outlive containers.
- Bind mounts connect a specific host path to a container path.
- Choose storage based on who should manage the data and how it should be shared.
