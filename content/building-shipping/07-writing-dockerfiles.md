# Writing Dockerfiles

## Learning Objectives

By the end of this lesson, you should be able to:

- Explain what a Dockerfile is.
- Understand the purpose of common Dockerfile instructions.
- Build an image from a Dockerfile.
- Run a container from your own image.

## 1. What Is a Dockerfile?

A Dockerfile is a text file containing instructions Docker uses to build an image.

It describes the base image, working directory, files to copy, commands to run during the build, and the default command to run when a container starts.

A Dockerfile is commonly named exactly `Dockerfile`, with no file extension.

## 2. Common Instructions

### FROM

Sets the base image:

```dockerfile
FROM nginx:alpine
```

### WORKDIR

Sets the working directory for subsequent instructions:

```dockerfile
WORKDIR /app
```

### COPY

Copies files from the build context into the image:

```dockerfile
COPY . .
```

### RUN

Executes a command while building the image. It is commonly used to install packages or prepare files:

```dockerfile
RUN echo "Built by DockerTutor" > /usr/share/nginx/html/index.html
```

### CMD

Provides the default command or arguments when a container starts. It can be overridden when you provide a command to `docker run`.

```dockerfile
CMD ["nginx", "-g", "daemon off;"]
```

### ENTRYPOINT

Defines the main executable for the container. `CMD` is often used to provide default arguments to an `ENTRYPOINT`.

`CMD` and `ENTRYPOINT` have related but different roles; neither is a command that runs during the image build.

## 3. Build Context

The build context is the set of files made available to the builder. When you run:

```bash
docker build -t dockertutor-web:1.0 .
```

The final `.` means the current directory is the build context.

Only files in the context can normally be copied with `COPY` or `ADD`. Keep the context small and avoid including secrets or unnecessary files.

## 4. .dockerignore

A `.dockerignore` file excludes matching files and directories from the build context.

Example:

```text
.git
.env
node_modules
*.log
```

Do not include secrets in an image or build context. Excluding `.env` is a useful precaution, but applications should still use a deliberate secrets-management approach.

## Example: Build a Custom Nginx Image

Create a directory containing a `Dockerfile`:

```dockerfile
FROM nginx:alpine

RUN echo '<h1>Hello from DockerTutor</h1>' \
    > /usr/share/nginx/html/index.html
```

Build it from that directory:

```bash
docker build -t dockertutor-web:1.0 .
```

Run it:

```bash
docker run -d \
  --name dockertutor-custom \
  -p 8080:80 \
  dockertutor-web:1.0
```

Visit `http://localhost:8080` to see the custom page.

## Challenge

1. Create a new directory for this challenge.
2. Add a `Dockerfile` based on `nginx:alpine`.
3. Replace the default page with a page that says `Hello from my custom image`.
4. Build the image with the tag `dockertutor-custom:1.0`.
5. Run a container named `dockertutor-custom` and publish host port `8080` to container port `80`.
6. Verify the page with a browser or `curl`.

## Hint

The essential instructions are:

```dockerfile
FROM nginx:alpine
RUN echo '<h1>Hello from my custom image</h1>' > /usr/share/nginx/html/index.html
```

Build with `docker build -t dockertutor-custom:1.0 .`.

## Cleanup

Remove only the container and image created for this challenge, after stopping the container:

```bash
docker stop dockertutor-custom
docker rm dockertutor-custom
docker image rm dockertutor-custom:1.0
```

If you used a different name or tag, substitute the exact values you created. Do not remove unrelated images or containers.

## Key Takeaways

- A Dockerfile describes how to build an image.
- `FROM`, `WORKDIR`, `COPY`, and `RUN` are build instructions.
- `CMD` and `ENTRYPOINT` define container startup behavior.
- The build context controls which files are available to the build.
- `.dockerignore` helps keep the context small and excludes unwanted files.
