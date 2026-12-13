
# Docker Basics

## Concept

Docker is a platform that allows you to build, package,
and run applications inside isolated environments called containers.

## Key Concepts

- **Container:** An isolated environment where an application runs.
- **Image:** A template used to create containers.
- **Docker Client:** The interface used to interact with Docker.
- **Docker Daemon:** The background service responsible for managing Docker objects.

## Example

```bash
docker version
```

This command displays information about the Docker Client and Server.

## Challenge

Run:

```bash
docker info
```

Inspect the Docker environment and identify the number of containers and images.

## Hint

If Docker cannot connect to the daemon, make sure the Docker service is running.
