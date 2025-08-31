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