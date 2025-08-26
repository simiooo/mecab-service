#!/bin/bash

# MeCab Microservice Builder Script
set -e

# First build the MeCab base image if not exists
if ! docker image inspect jp-translate-mecab:latest >/dev/null 2>&1; then
    echo "Building MeCab base image..."
    cd mecab
    ./build.sh
    cd ..
fi

# Build the microservice image
IMAGE_NAME="jp-translate-mecab-service"
IMAGE_TAG="latest"

echo "Building MeCab microservice image..."
docker build -t $IMAGE_NAME:$IMAGE_TAG -f mecab-service/Dockerfile .

echo "Microservice image built successfully: $IMAGE_NAME:$IMAGE_TAG"
echo ""
echo "To run the microservice:"
echo "  docker run -it --rm -p 8081:8081 $IMAGE_NAME:$IMAGE_TAG"
echo ""
echo "Or use docker-compose to start all services:"
echo "  docker-compose up -d"
echo ""
echo "API will be available at: http://localhost:8081"