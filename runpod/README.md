# RunPod Deployment

This directory contains configuration to deploy Old-Monkey to a RunPod instance, utilizing the existing VLM running on the pod.

## Prerequisites

- A running RunPod instance (e.g., with PyTorch/Tensorflow).
- HTTP Service (VLM) running on Port 8000 on the pod.
- SSH access to the pod.

## Installation

1.  **Copy Files**
    Copy the entire project to the RunPod instance.

    ```bash
    # Example using rsync (replace user@ip with your pod details)
    rsync -avz --exclude '.git' --exclude 'node_modules' ../ user@<pod-ip>:/workspace/old-monkey
    ```

    _Alternatively, you can git clone if you have the repo hosted._

2.  **SSH into Pod**

    ```bash
    ssh user@<pod-ip>
    ```

3.  **Run Setup**
    Navigate to the `runpod` directory and run the setup script.
    ```bash
    cd /workspace/old-monkey/runpod
    chmod +x setup.sh
    ./setup.sh
    ```

## Configuration

The `docker-compose.yml` is configured to:

- Run the Backend (App), Frontend, Postgres, Redis, MinIO, and Qdrant.
- Connect to the **VLM on localhost:8000** (via `host.docker.internal`).
- Expose the **Frontend on Port 3000**.

## Access

Once running:

- **Frontend**: http://<pod-ip>:3000 (You may need to enable a TCP Port in RunPod or use SSH Tunneling).

### SSH Tunneling (Recommended)

If RunPod doesn't expose port 3000 publicly:

```bash
ssh -L 3000:localhost:3000 user@<pod-ip>
```

Then open `http://localhost:3000` in your local browser.
