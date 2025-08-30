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