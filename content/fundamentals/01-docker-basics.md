# Docker Basics

## Learning Objectives

By the end of this lesson, you should be able to:

- Explain what Docker is and why containers are useful.
- Distinguish containers from virtual machines.
- Describe the roles of the Docker client and daemon.
- Explain the difference between an image and a container.

## 1. What Is Docker?

Docker is a platform for building, distributing, and running applications in containers.

A **container** packages an application and the things it needs to run into an isolated environment. Containers share the host operating system's kernel, while keeping application processes and parts of the filesystem, network, and other resources isolated.

This makes it easier to run an application consistently across development, testing, and production environments.

## 2. Containers vs. Virtual Machines

A virtual machine (VM) virtualizes hardware and typically runs a complete guest operating system. A container isolates processes while sharing the host kernel.

In general:

- VMs include a guest operating system and are usually heavier.
- Containers usually start faster and use fewer resources.
- Both provide isolation, but they do it at different layers.
- Containers are not a replacement for every VM use case.

## 3. Docker's Main Components

### Docker Client

The Docker CLI is the command-line interface you use, for example:

```bash
docker ps
```

The client sends requests to the Docker daemon.

### Docker Daemon

The daemon (`dockerd`) runs in the background. It manages Docker objects such as images, containers, networks, and volumes.

### Docker Engine

Docker Engine is the client-server technology that includes the daemon and APIs used to manage Docker resources.

## 4. Images and Containers

An **image** is a read-only template used to create containers. It contains the application and its required files and metadata.

A **container** is a running or stopped instance created from an image.

Think of an image as a class and a container as an object created from that class. You can create multiple containers from the same image.

## Example

Check the versions of the Docker client and server:

```bash
docker version
```

The output has separate client and server sections. If the server section cannot be reached, the CLI may be installed while the Docker daemon is unavailable.

## Challenge

1. Run `docker version`.
2. Run `docker info`.
3. From the output of `docker info`, identify:
   - The number of containers.
   - The number of running containers.
   - The number of images.

Do not change or remove any existing Docker resources during this challenge.

## Hint

`docker version` reports client and server version information. `docker info` reports details about the Docker Engine and its environment.

If Docker cannot connect to the daemon, check whether the Docker service is running and whether your user has permission to access it.

## Key Takeaways

- Docker helps package and run applications in containers.
- Containers share the host kernel; VMs typically run a guest OS.
- The Docker client sends requests to the daemon.
- Images are templates; containers are instances created from images.
