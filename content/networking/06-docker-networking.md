# Docker Networking

## Learning Objectives

By the end of this lesson, you should be able to:

- Explain why containers need networks.
- Understand the default bridge network.
- Create a user-defined bridge network.
- Connect containers and use container-name DNS.

## 1. Why Docker Networking?

Containers often need to communicate with other containers or with services outside Docker.

For example, a web application may need to connect to a database. Docker networking provides ways to connect containers while keeping their network configuration separate from unrelated workloads.

## 2. The Default Bridge Network

When you run a container without specifying a network, Docker generally connects it to the default `bridge` network.

Containers on the default bridge can communicate using IP addresses, but automatic name-based DNS discovery is not provided in the same way as it is on a user-defined bridge network.

## 3. Create a User-Defined Bridge Network

Create a network:

```bash
docker network create dockertutor-net
```

List networks:

```bash
docker network ls
```

Inspect it:

```bash
docker network inspect dockertutor-net
```

A user-defined bridge network provides better isolation and supports container-name DNS resolution between attached containers.

## 4. Connect Containers

Start a container on the network:

```bash
docker run -d \
  --name dockertutor-web \
  --network dockertutor-net \
  nginx:alpine
```

Start a second container on the same network and make a request to the first by its container name:

```bash
docker run --rm \
  --network dockertutor-net \
  curlimages/curl:latest \
  http://dockertutor-web
```

The request should receive the Nginx response. The second container can resolve `dockertutor-web` because both containers are attached to the same user-defined network.

## 5. Inspect Network Connections

```bash
docker network inspect dockertutor-net
```

Look for the `Containers` section to see which containers are attached.

You can also connect an existing container:

```bash
docker network connect dockertutor-net CONTAINER_NAME
```

And disconnect it:

```bash
docker network disconnect dockertutor-net CONTAINER_NAME
```

Replace `CONTAINER_NAME` with a container you intentionally created for this lesson.

## Challenge

1. Create a network named `dockertutor-net`.
2. Start an Nginx container named `dockertutor-web` on that network.
3. Use a temporary `curlimages/curl` container on the same network to request `http://dockertutor-web`.
4. Inspect the network and identify the connected Nginx container.

If either name already exists, inspect the existing resource first instead of deleting it.

## Hint

Both containers must be attached to the same user-defined network. Use `--network dockertutor-net` when starting each container.

## Cleanup

Stop and remove only the Nginx container created for this challenge, then remove the network:

```bash
docker rm -f dockertutor-web
docker network rm dockertutor-net
```

Do not run these commands if those names refer to resources you did not create for this lesson.

## Key Takeaways

- Docker networks let containers communicate.
- The default bridge and user-defined bridge networks have different discovery behavior.
- User-defined bridge networks support name-based DNS between attached containers.
- `docker network inspect` shows network configuration and connected containers.
