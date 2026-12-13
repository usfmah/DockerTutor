# Container Management

## Learning Objectives

By the end of this lesson, you should be able to:

- List running and stopped containers.
- Stop, start, and restart a container.
- Read container logs.
- Execute a command inside a running container.
- Remove a container safely.

## 1. List Containers

Show running containers:

```bash
docker ps
```

Show all containers, including stopped ones:

```bash
docker ps -a
```

Each container has an ID and can also have a name. Prefer names when you have assigned meaningful ones.

## 2. Stop, Start, and Restart

Stop a running container gracefully:

```bash
docker stop dockertutor-web
```

Start an existing stopped container:

```bash
docker start dockertutor-web
```

Restart a container:

```bash
docker restart dockertutor-web
```

Stopping a container does not delete it. Its writable container layer remains until the container is removed.

## 3. Read Logs

Display logs produced by the container's main process:

```bash
docker logs dockertutor-web
```

Follow new log output as it arrives:

```bash
docker logs -f dockertutor-web
```

Press `Ctrl+C` to stop following logs; this does not stop the container.

## 4. Execute a Command in a Running Container

Use `docker exec` to run a command inside an existing running container:

```bash
docker exec dockertutor-web nginx -v
```

To open a shell when the image provides one:

```bash
docker exec -it dockertutor-web sh
```

Type `exit` to leave the shell. The container keeps running.

## 5. Remove a Container

A stopped container can be removed with:

```bash
docker rm dockertutor-web
```

A running container normally must be stopped first. Docker supports force removal, but it is better to stop it explicitly while learning.

Removing a container does not automatically remove the image it was created from, and named volumes have their own lifecycle.

## Challenge

Use the `dockertutor-web` container created in the previous lesson:

1. List it with `docker ps`.
2. Read its logs.
3. Execute `nginx -v` inside it.
4. Stop it.
5. Confirm it appears in `docker ps -a` as stopped.
6. Start it again and confirm it is running.

Do not remove the container yet; later lessons may use the same DockerTutor-managed resource.

## Hint

Useful commands:

```bash
docker ps -a
docker logs dockertutor-web
docker exec dockertutor-web nginx -v
docker stop dockertutor-web
docker start dockertutor-web
```

## Key Takeaways

- `docker ps` lists running containers; `docker ps -a` includes stopped ones.
- Stop and start change container state without deleting it.
- `docker logs` displays process output.
- `docker exec` runs a command inside a running container.
- `docker rm` deletes a container.
