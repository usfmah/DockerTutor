# Docker Compose

## Learning Objectives

By the end of this lesson, you should be able to:

- Explain why Docker Compose is useful.
- Describe the structure of a Compose file.
- Start and stop a multi-container application.
- Inspect service status and logs.

## 1. What Is Docker Compose?

Docker Compose is a tool for defining and running multi-container applications.

Instead of writing a long `docker run` command for every service, you describe the application's services, networks, volumes, and configuration in a YAML file.

A Compose file is commonly named `compose.yaml`.

## 2. Services

A service describes how to run a container as part of the application.

For example, an application might have:

- An `app` service for the backend.
- A `db` service for PostgreSQL.

Compose creates and manages the containers for these services.

## 3. A PostgreSQL Example

Create a new directory and add this `compose.yaml`:

```yaml
services:
  db:
    image: postgres:17-alpine
    environment:
      POSTGRES_USER: dockertutor
      POSTGRES_PASSWORD: local-learning-password
      POSTGRES_DB: dockertutor
    ports:
      - "5432:5432"
    volumes:
      - db-data:/var/lib/postgresql/data

volumes:
  db-data:
```

This example is for local learning only. Do not use the sample password in a production environment. If host port `5432` is already occupied, change the host side of the mapping, for example to `5433:5432`.

## 4. Start the Application

From the directory containing `compose.yaml`, run:

```bash
docker compose up -d
```

Compose reads the file, creates the required network and volume, and starts the service container in detached mode.

To see service status:

```bash
docker compose ps
```

To view logs:

```bash
docker compose logs db
```

To follow logs:

```bash
docker compose logs -f db
```

Press `Ctrl+C` to stop following logs; it does not stop the service.

## 5. Stop the Application

Stop and remove the containers and network created for this Compose project:

```bash
docker compose down
```

By default, named volumes are preserved. This is useful when you want to stop the application without deleting its database data.

To also remove volumes created for this Compose project:

```bash
docker compose down -v
```

Be careful: `-v` removes the Compose project's named volumes and therefore deletes the stored database data. Use it only when you intentionally want to reset this practice environment.

## 6. Environment Variables

Compose supports environment variables and variable substitution. Avoid committing real credentials to source control. For real projects, use a suitable secret-management strategy and protect local environment files.

## Challenge

1. Create a directory named `dockertutor-compose`.
2. Add the PostgreSQL `compose.yaml` shown above.
3. Start the service with `docker compose up -d`.
4. Check its status with `docker compose ps`.
5. Read its logs.
6. Stop the project with `docker compose down`.

Keep the named volume unless you intentionally want to delete the practice database data.

## Hint

Run Compose commands from the directory containing `compose.yaml`. If startup fails because port `5432` is occupied, change the host port mapping while keeping the container port as `5432`.

## Key Takeaways

- Compose describes multi-container applications in YAML.
- A service defines how a container should run.
- `docker compose up -d` starts the project.
- `docker compose ps` and `docker compose logs` help inspect it.
- `docker compose down` removes project containers and network; named volumes are preserved unless `-v` is supplied.
