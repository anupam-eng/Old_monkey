#!/bin/bash

# Setup script for Old-Monkey on RunPod
# Usage: ./setup.sh

set -e

echo "Starting Old-Monkey setup on RunPod..."

# Check for Docker
if ! command -v docker &> /dev/null; then
    echo "Docker not found. Attempting to install..."
    # Config for standard Ubuntu/Debian pods
    apt-get update && apt-get install -y docker.io docker-compose
fi

# Check for Docker Compose
if ! command -v docker-compose &> /dev/null; then
    echo "Docker Compose not found. Please install it."
    # Try plugin style
    if ! docker compose version &> /dev/null; then
       echo "Neither 'docker-compose' nor 'docker compose' found. Exiting."
       exit 1
    fi
    DOCKER_COMPOSE_CMD="docker compose"
else
    DOCKER_COMPOSE_CMD="docker-compose"
fi

echo "Using command: $DOCKER_COMPOSE_CMD"

# Ensure we are in the right directory
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
cd "$SCRIPT_DIR"

echo "Building images..."
$DOCKER_COMPOSE_CMD build

echo "Starting services..."
$DOCKER_COMPOSE_CMD up -d

echo "Services started!"
echo "Frontend: http://localhost:3000 (Proxy this port)"
echo "Backend: http://localhost:8080"
echo "Check logs with: $DOCKER_COMPOSE_CMD logs -f"
