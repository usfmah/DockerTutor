# Running Containers

## Learning Objectives

By the end of this lesson, you should be able to:

- Create and run a container from an image.
- Explain detached mode.
- Publish a container port on the host.
- Give a container a predictable name.

## 1. Create and Run a Container

The basic command is:

```bash
docker run nginx:alpine
```

Docker checks whether the image exists locally. If it does not, Docker tries to pull it, then creates and starts a container.

For a web server, the process normally runs in the foreground. This means the terminal remains attached to the container's output.

## 2. Detached Mode

Use `-d` (detached mode) to run the container in the background:

```bash
docker run -d nginx:alpine
```

Docker prints the new container ID and returns control to your terminal.

## 3. Name a Container

Docker can generate a name automatically. Use `--name` to choose one yourself:

```bash
docker run -d --name dockertutor-nginx nginx:alpine
```

A clear name makes it easier to refer to the container in later commands.

## 4. Publish a Port

A process listening inside a container is not automatically reachable through a host port.

Use `-p HOST_PORT:CONTAINER_PORT` to publish a port:

```bash
docker run -d \
  --name dockertutor-web \
  -p 8080:80 \
  nginx:alpine
```

This maps port `8080` on your host to port `80` inside the container.

You can then open:

```text
http://localhost:8080
```

If port 8080 is already in use, choose another available host port, such as `8081`, and use that port in the URL.

## 5. Run Interactively

The `-it` flags are commonly used together for interactive terminal sessions:

```bash
docker run --rm -it alpine sh
```

- `-i` keeps standard input open.
- `-t` allocates a pseudo-terminal.
- `--rm` removes the container when it exits.

Inside the Alpine shell, try `cat /etc/os-release`, then type `exit`.

## Challenge

Start an Nginx container in detached mode with:

- The name `dockertutor-web`.
- Host port `8080` mapped to container port `80`.
- The image `nginx:alpine`.

Then open `http://localhost:8080` in your browser or test it with:

```bash
curl http://localhost:8080
```

If the name is already in use, inspect that container before deciding what to do. Do not remove an unrelated container.

## Hint

The command structure is:

```bash
docker run -d --name NAME -p HOST_PORT:CONTAINER_PORT IMAGE
```

For this lesson, use the exact name and ports from the challenge.

## Key Takeaways

- `docker run` creates and starts a container.
- `-d` runs it in the background.
- `--name` assigns a predictable name.
- `-p` publishes a container port on the host.
- `-it` is useful for interactive terminal sessions.
