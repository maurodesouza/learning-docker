# Docker

## Basic Commands

### Create Containers

```bash
    docker run [params] image-name [command]
```

#### Params

- **--name** : It gives a custom name to container;
- **--rm** : It will remove container after it execute;
- **-p** : Export a container port | 8080:80 -> host:8080 will be redirect to container:80
- **-d** : Detach container from terminal
- **-it** : [-i interactive | -t tty] Keeps STDIN open and allocates a terminal, allowing real-time interaction (e.g. bash)

---

### Start and Stop

```bash
    docker start <name|id>
    docker stop <name|id>
```

---

### Remove

```bash
    docker rm <name|id> <name|id> // Remove specified
    docker rm -f $(docker ps -a -q) // Remove all
```

#### Params

- **-f**: It will force exclusion of container

---

### Execute commands into a running container

```bash
    docker exec -it <nome|id> <command>
    docker exec -it <nome|id> bash // To access shell bash
```

---

### Attach

It will connect the current terminal to the main container process

```bash
    docker attach <nome|id>
```

---

## Volumes

### Docker Storage: Volumes vs Bind Mounts

| Feature              | Volumes (Docker-managed)                            | Bind Mounts (Host-managed)                    |
|----------------------|------------------------------------------------------|-----------------------------------------------|
| Location             | Stored under Docker’s path (`/var/lib/docker/volumes`) | Any path on the host filesystem               |
| Management           | Docker manages creation, naming, and cleanup         | User specifies exact host path                |
| Data persistence     | Persists even if container is removed (as long as volume exists) | Persists as long as the host path exists      |
| Sync behavior        | Changes inside container are saved in the volume     | Changes on host are immediately reflected in container and vice-versa |
| Use case             | Production, when data should outlive containers and stay isolated from host paths | Development, when you need live editing and fast iteration |

### Bind Mount

```bash
docker run -v [host/path]:[container/path] image
docker run --mount type=bind,source=[host/path],target=[container/path] image
```

*OBS*: It needs to be absolute path, use "$(pwd)" to get the current dir path.

### Volumes

```bash
docker run -v [volume_name]:[container/path] image
```

*OBS*: If it doesn't exist, docker will create a volume with the specified name.

### Inspect volumes

```bash
docker volume ls                // List volumes
docker volume inspect <name>    // Inspect
```

### Remove Volumes

```bash
docker volume rm <name>          // Remove specified
docker volume prune              // Remove all unused
```

## Docker File

A Dockerfile is a text file that contains a set of instructions to build a Docker image. It allows us to create custom images by defining the base image, copying files, installing dependencies, setting environment variables, specifying commands, and more.

<br />

Each instruction in a Dockerfile creates a separate image layer. Docker caches these layers to speed up subsequent builds. If any instruction changes, all layers below it in the Dockerfile are invalidated and will be rebuilt. This is why the order of instructions affects build performance.

<br />

| Layer / Instruction                      | Purpose                                                                                              | Required?                               | Notes                                                                                                                     | Override / Runtime Options                                                                                 |
| ---------------------------------------- | ---------------------------------------------------------------------------------------------------- | --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `FROM image[:tag]`                       | Sets the base image for the Docker image.                                                            | Required                                | Without a base image, you would need to build everything from scratch (`scratch`). Can use `ARG` to parameterize the tag. | Cannot be overridden at runtime; only at build time using `ARG` or changing the Dockerfile.                |
| `COPY <src> <dest>`                      | Copies files or directories from the build context into the container.                               | Recommended                             | Helps leverage layer caching for faster builds if files haven’t changed.                                                  | Cannot be overridden at runtime; only changes by rebuilding the image.                                     |
| `RUN command`                            | Executes a command during image build, typically to install dependencies or prepare the environment. | Recommended                             | Creates a new image layer with the changes applied.                                                                       | Cannot be overridden at runtime; only changes by rebuilding the image.                                     |
| `CMD ["command", "arg1", "arg2"]`        | Defines the default command to run when the container starts. Can be overridden at runtime.          | At least `CMD` or `ENTRYPOINT` required | Without it or `ENTRYPOINT`, the container will start and immediately exit.                                                | Can be overridden at runtime by specifying a command in `docker run`, e.g., `docker run image newcommand`. |
| `ENTRYPOINT ["command", "arg1", "arg2"]` | Defines the fixed command that always runs when the container starts.                                | Optional                                | Often used together with `CMD` for default arguments.                                                                     | Can be overridden at runtime with `docker run --entrypoint newcommand`.                                    |
| `SHELL ["executable", "params"]` | Changes the shell used for `RUN`, `CMD`, `ENTRYPOINT` instructions.               | Optional  | Mainly used when a different shell is needed (e.g., Windows containers). | Can be overridden at build time by specifying a different `SHELL` instruction. |
| `WORKDIR /path`                          | Sets the working directory inside the container. All subsequent commands run relative to this path.  | Optional                                | Simplifies copying files and running commands without using absolute paths.                                               | Can be changed at runtime by specifying a command with a full path or using `docker run -w /new/path`.     |
| `VOLUME ["/path"]`                       | Declares a mount point for persistent or shared data.                                                | Optional                                | Useful for keeping data outside the container filesystem.                                                                 | Can be overridden or added at runtime with `docker run -v host_path:/path`.                                |
| `LABEL key=value`                | Adds metadata to the image (author, version, description, etc.).                  | Optional  | Useful for documentation, automation, and CI/CD pipelines.               | Cannot be overridden at runtime; only changed by rebuilding the image.         |
| `EXPOSE <port>`                          | Documents the ports the container listens on at runtime.                                             | Optional                                | Does not publish the port by itself; it’s informative for users and tools.                                                | Actual port mapping is done at runtime with `docker run -p host_port:container_port`.                      |
| `ARG ARG_NAME=value`                     | Defines a build-time variable, usable in instructions like `FROM`. Exists only during image build.   | Optional                                | Allows parameterizing the Dockerfile without editing it directly.                                                         | Can be overridden at build time with `docker build --build-arg ARG_NAME=value`.                            |
| `ENV NAME=value`                         | Sets environment variables available at container runtime.                                           | Optional                                | Can be overridden at runtime using `docker run -e NAME=value`.                                                            | Can be overridden at runtime with `docker run -e NAME=value` or in `docker-compose.yml`.                   |
| `USER username`                          | Switches to a different user for subsequent commands and container runtime.                          | Optional                                | Helps avoid running the container as root, improving security.                                                            | Can be overridden at runtime with `docker run --user username`.                                            |
| `HEALTHCHECK CMD ["command"]`            | Periodically checks if the application inside the container is healthy.                              | Optional                                | Useful for monitoring and orchestration tools.                                                                            | Can be overridden at build time with `--health-cmd="..."` or at runtime with `--no-healthcheck`.           |
| `ONBUILD <instruction>`          | Sets instructions to be executed **when another image inherits from this image**. | Optional  | Often used in base images to prepare for child images.                   | Cannot be overridden at runtime; only affects child builds.                    |
| `STOPSIGNAL signal`              | Defines which signal the container should receive to stop gracefully.             | Optional  | Useful for applications that need proper shutdown handling.              | Can be overridden at runtime with `docker run --stop-signal SIGNAL`.           |

---

## Network

Docker containers run in isolated networks, but they can communicate with each other if they are on the same network.

* Each container gets its own IP address inside the network.
* Containers on the same network can reach each other using the **container or service name** as the hostname.
* `localhost` inside a container refers only to that container, not to other containers or the host.
* Port mapping (`-p` or `ports:` in Compose) is only needed to access a container from outside the network.
* Using a user-defined network in Docker Compose makes communication between containers easier and predictable.

## Docker Compose

Docker Compose is a tool for **orchestrating multiple containers** easily, mainly used in development and testing. It uses a YAML file (`docker-compose.yml`) to define **services**, **networks**, **volumes**, and **environment configurations**.

### Basic `docker-compose.yml` structure

```yaml
version: '3.8'

services:
  app:
    image: my-registry/app:1.0.0
    ports:
      - "8080:80"
    environment:
      - DATABASE_URL=${DATABASE_URL} # Reads from .env in the same folder as docker-compose.yml
    volumes:
      - app-data:/app/data
    networks:
      - app-network

    app:
        build:
            context: ./folder
            dockerfile: Dockerfile
        ports:
        - "8080:80"
        env_file:
            - ./go-app/.env

  db:
    image: postgres:15
    environment:
      - POSTGRES_USER=user
      - POSTGRES_PASSWORD=password
      - POSTGRES_DB=mydb
    volumes:
      - db-data:/var/lib/postgresql/data
    networks:
      - app-network

volumes:
  app-data:
  db-data:

networks:
  app-network:
```

### Basic Commands

```bash
docker-compose up -d                  # Starts all services in the background
docker-compose down                   # Stops and removes all containers, networks, and volumes
docker-compose ps                     # Lists running containers
docker-compose logs -f                # Streams logs in real-time
docker-compose exec <service> <cmd>   # Runs a command inside a running container
docker-compose restart <service>      # Restarts a specific service
docker-compose pull <service>         # Updates the service image
```

### Best Practices

* **Environment variables**: Use a `.env` file to avoid exposing secrets directly in the YAML.
* **Volumes**: Separate persistent data (e.g., `db-data`) from temporary files.
* **Networks**: Prefer custom networks (`app-network`) for predictable inter-container communication.
* **Image updates**: Always run `docker-compose pull` followed by `docker-compose up -d` to apply the latest image version.
* **Logs**: Use `docker-compose logs -f` to monitor multiple services in real-time.
