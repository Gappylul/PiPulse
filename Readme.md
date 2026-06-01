# 🍰 PiPulse

A lightweight daemon for monitoring and managing a Raspberry Pi remotely. Exposes a small HTTP API for reading hardware metrics and triggering system actions.

## Features

- CPU temperature, load averages, memory usage, and disk usage via a single `/status` endpoint
- Remote reboot via a POST request
- Runs as a single static binary inside a minimal Alpine container
- Designed to be deployed on-device with Kubernetes (e.g. k3s) or Docker

## API

### `GET /status`

Returns current hardware metrics as JSON.

```json
{
  "cpu_temp": "51.2°C",
  "load_avg": "0.42 0.38 0.31",
  "memory_usage": "34.7% (of 3.7 GB)",
  "disk_usage": "18.3% used"
}
```

### `POST /action/reboot`

Triggers an immediate system reboot. Returns `202 Accepted` before the reboot is issued.

```json
{ "message": "Reboot command sent successfully..." }
```

## Project Structure

```
.
├── cmd/
│   └── daemon/
│       └── main.go          # HTTP server and route handlers
├── internal/
│   └── system/
│       └── system.go        # Hardware metrics (temp, load, mem, disk)
├── Dockerfile
└── deployment-example.yaml  # Example manifest with comments
```

## Deployment

### Prerequisites

- A Raspberry Pi (or any Linux host) running k3s, K3d, or a Docker-capable environment
- Access to push images to a container registry (e.g. GHCR)

### Build and push the image

```bash
docker buildx build \
  --platform linux/arm64 \
  -t ghcr.io/<your_username>/pipulse:latest \
  --push .
```

### Deploy to Kubernetes

Edit `deployment.yaml` and replace the image reference with your registry path, then apply:

```bash
kubectl apply -f deployment.yaml
```

The daemon will be available on port `7777` of the host node. Because the deployment uses `hostNetwork: true`, no additional `Service` or `Ingress` is needed for local access.

### Docker (standalone)

```bash
docker run -d \
  --privileged \
  --network host \
  ghcr.io/<your_username>/pipulse:latest
```

`--privileged` is required to read `/sys/class/thermal/` and execute `shutdown`.

## Configuration

All configuration is currently compiled in. The listen port defaults to `:7777` and is defined as a constant in `cmd/daemon/main.go`.

## Requirements

- Linux host (reads from `/proc` and `/sys`)
- Privileged container or equivalent host permissions for temperature and reboot access

## Todo

-[ ] CLI tool for accessing the endoints easily
-[ ] More features 