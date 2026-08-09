# Part 3: Containerized HTTP Service with Docker

This guide explains how to build, run, and manage the Go HTTP service inside a Docker container on a Linux VM using VMware Workstation with NAT networking.

The service exposes two HTTP endpoints:

- `/health`
- `/compute`

VM IP Address:

```text
192.168.220.128
```

---

# Prerequisites

## 1. Install Docker on the VM

Install the official Docker version on Ubuntu:

```bash
apt update
apt install -y ca-certificates curl gnupg lsb-release

install -m 0755 -d /etc/apt/keyrings

curl -fsSL https://download.docker.com/linux/ubuntu/gpg \
| gpg --dearmor -o /etc/apt/keyrings/docker.gpg

chmod a+r /etc/apt/keyrings/docker.gpg

echo \
  "deb [arch=$(dpkg --print-architecture) \
  signed-by=/etc/apt/keyrings/docker.gpg] \
  https://download.docker.com/linux/ubuntu \
  $(lsb_release -cs) stable" \
| tee /etc/apt/sources.list.d/docker.list > /dev/null

apt update

apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin
```

Verify installation:

```bash
docker --version
```

---

## 2. Add User to Docker Group

To use Docker commands without `sudo`:

```bash
usermod -aG docker $USER
newgrp docker
```

> Note: All commands in this README are written without `sudo`.
> If your user is not added to the `docker` group, simply prepend `sudo` to the commands.

---

## 3. Configure Docker Registry Mirrors (Recommended)

If Docker image downloads are slow or fail due to network restrictions, configure registry mirrors:

```bash
mkdir -p /etc/docker

tee /etc/docker/daemon.json <<-'EOF'
{
  "registry-mirrors": [
    "https://docker.arvancloud.ir",
    "https://docker.iranrepo.ir"
  ]
}
EOF
```

Restart Docker:

```bash
systemctl restart docker
```

---

## 4. Get the Project Files

Clone the repository:

```bash
git clone <repository-url>
```

Or copy the project files manually into the VM.

Example project structure:

```text
part3/
├── main.go
└── Dockerfile
```

---

# Dockerfile Overview

The project uses a multi-stage Docker build:

1. **Build Stage**
   - Uses `golang:1.21-alpine`
   - Compiles the Go application

2. **Runtime Stage**
   - Uses a lightweight `alpine` image
   - Copies only the compiled binary

This reduces the final image size and improves performance.

---

# Build the Docker Image

Navigate to the `part3` directory:

```bash
cd part3
```

Build the Docker image:

```bash
docker build -t calc-service .
```

## Explanation

- `docker build`
  - Builds a Docker image from the Dockerfile

- `-t calc-service`
  - Assigns the image name/tag `calc-service`

- `.`
  - Uses the current directory as the build context

After the build completes, verify the image:

```bash
docker images
```

You should see an image named:

```text
calc-service
```

---

# Run the Container

Start the container:

```bash
docker run -d -p 8080:8080 --name my-calc-container calc-service
```

## Explanation

- `-d`
  - Runs the container in detached mode (background)

- `-p 8080:8080`
  - Maps host port `8080` to container port `8080`

- `--name my-calc-container`
  - Assigns a friendly container name

Verify the container is running:

```bash
docker ps
```

Expected output example:

```text
CONTAINER ID   IMAGE          PORTS                    NAMES
xxxxxx         calc-service   0.0.0.0:8080->8080/tcp  my-calc-container
```

---

# Test the Service Inside the VM

## Test `/health`

```bash
curl http://localhost:8080/health
```

Expected output:

```text
OK
```

---

## Test `/compute`

```bash
curl "http://localhost:8080/compute?op=add&a=5&b=7"
```

Expected output:

```json
{
  "operation": "add",
  "a": 5,
  "b": 7,
  "result": 12
}
```

---

# Configure Port Forwarding in VMware Workstation (NAT)

To access the service from the host machine, configure port forwarding on VMware NAT.

## Step-by-Step Instructions

### 1. Open Virtual Network Editor

In VMware Workstation:

```text
Edit → Virtual Network Editor
```

---

### 2. Click "Change Settings"

Administrator privileges may be required.

---

### 3. Select VMnet8 (NAT)

Choose:

```text
VMnet8 (NAT)
```

---

### 4. Open NAT Settings

Click:

```text
NAT Settings...
```

---

### 5. Add a Port Forwarding Rule

Click:

```text
Add
```

Fill the fields as follows:

| Field | Value |
|---|---|
| Host Port | 8080 |
| Guest IP Address | 192.168.220.128 |
| Guest Port | 8080 |
| Protocol | TCP |

Click:

```text
OK
```

Then click:

```text
OK
```

again to save settings.

---

### 6. Verify VM IP Address

Inside the VM:

```bash
ip a
```

Make sure the VM IP is still:

```text
192.168.220.128
```

---

# Test the Service from the Host Machine

From the host OS terminal (Windows CMD, PowerShell, or Linux terminal):

```bash
curl http://localhost:8080/health
```

Expected output:

```text
OK
```

You can also test using a web browser:

```text
http://localhost:8080/health
```

---

# Docker Management Commands

## Container Management

| Command | Description |
|---|---|
| `docker ps` | Show running containers |
| `docker ps -a` | Show all containers |
| `docker logs my-calc-container` | View container logs |
| `docker logs -f my-calc-container` | Follow logs in real time |
| `docker stop my-calc-container` | Stop the container |
| `docker start my-calc-container` | Start the container |
| `docker restart my-calc-container` | Restart the container |
| `docker exec -it my-calc-container /bin/sh` | Open shell inside container |
| `docker rm my-calc-container` | Remove stopped container |
| `docker rm -f my-calc-container` | Force remove running container |

---

## Image Management

| Command | Description |
|---|---|
| `docker images` | List Docker images |
| `docker rmi calc-service` | Remove Docker image |
| `docker rmi -f calc-service` | Force remove image |

---

## Cleanup Commands

| Command | Description |
|---|---|
| `docker system prune` | Remove unused resources |
| `docker system prune -a` | Remove all unused images and containers |
| `docker container prune` | Remove stopped containers |
| `docker image prune` | Remove dangling images |

---

# Troubleshooting

## 1. connection refused

Possible causes:

- Container is not running
- Port forwarding is incorrect
- Firewall is blocking connections

Check container status:

```bash
docker ps
```

Verify port mapping exists:

```text
0.0.0.0:8080->8080/tcp
```

Temporarily disable firewall:

```bash
ufw disable
```

---

## 2. failed to fetch token / image pull errors

This usually indicates network or registry access problems.

### Verify internet access

```bash
curl -I https://www.google.com
```

### Restart Docker

```bash
systemctl restart docker
```

### Verify mirror configuration

Check:

```bash
cat /etc/docker/daemon.json
```

Expected content:

```json
{
  "registry-mirrors": [
    "https://docker.arvancloud.ir",
    "https://docker.iranrepo.ir"
  ]
}
```

---

## 3. Port forwarding does not work

Possible causes:

- Wrong VM IP address
- VMware NAT rule not saved correctly
- Container not listening on port 8080

Verify VM IP:

```bash
ip a
```

Verify service is listening:

```bash
docker ps
```

Expected:

```text
0.0.0.0:8080->8080/tcp
```

---

## 4. Permission denied when using Docker

If Docker commands fail with permission errors:

```text
Got permission denied while trying to connect to the Docker daemon socket
```

Add the user to the Docker group:

```bash
usermod -aG docker $USER
newgrp docker
```

Or use `sudo` before Docker commands.

---

# Summary

In this part of the project, you successfully:

- Built a Docker image for a Go HTTP service
- Ran the service inside a Docker container
- Exposed the service using port mapping
- Configured VMware NAT port forwarding
- Accessed the service from both VM and host machine
- Learned essential Docker management commands
- Troubleshot common Docker and networking issues