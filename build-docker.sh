#!/bin/bash

# Docker build script for Salary Advance Loan Service
# This script builds different variants of the Docker image for optimal size

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Default values
IMAGE_NAME="salary-advance-loan-service"
TAG="latest"
VARIANT="scratch"

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to show usage
show_usage() {
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  -n, --name NAME     Image name (default: salary-advance-loan-service)"
    echo "  -t, --tag TAG       Image tag (default: latest)"
    echo "  -v, --variant TYPE  Build variant: scratch, distroless, multiarch (default: scratch)"
    echo "  -h, --help          Show this help message"
    echo ""
    echo "Variants:"
    echo "  scratch     - Ultra-minimal image using scratch base (smallest size)"
    echo "  distroless  - Distroless image with security features"
    echo "  multiarch   - Multi-architecture build"
    echo ""
    echo "Examples:"
    echo "  $0                                    # Build with scratch variant"
    echo "  $0 -v distroless -t v1.0.0          # Build distroless variant with tag"
    echo "  $0 -n my-app -t dev -v multiarch     # Build multiarch with custom name"
}

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -n|--name)
            IMAGE_NAME="$2"
            shift 2
            ;;
        -t|--tag)
            TAG="$2"
            shift 2
            ;;
        -v|--variant)
            VARIANT="$2"
            shift 2
            ;;
        -h|--help)
            show_usage
            exit 0
            ;;
        *)
            print_error "Unknown option: $1"
            show_usage
            exit 1
            ;;
    esac
done

# Validate variant
case $VARIANT in
    scratch|distroless|multiarch)
        ;;
    *)
        print_error "Invalid variant: $VARIANT"
        print_error "Valid variants: scratch, distroless, multiarch"
        exit 1
        ;;
esac

# Set Dockerfile based on variant
case $VARIANT in
    scratch)
        DOCKERFILE="Dockerfile"
        ;;
    distroless)
        DOCKERFILE="Dockerfile.distroless"
        ;;
    multiarch)
        DOCKERFILE="Dockerfile.multiarch"
        ;;
esac

# Check if Dockerfile exists
if [[ ! -f "$DOCKERFILE" ]]; then
    print_error "Dockerfile not found: $DOCKERFILE"
    exit 1
fi

# Build the image
print_status "Building Docker image..."
print_status "Image: $IMAGE_NAME:$TAG"
print_status "Variant: $VARIANT"
print_status "Dockerfile: $DOCKERFILE"

# Build command based on variant
if [[ "$VARIANT" == "multiarch" ]]; then
    print_status "Building multi-architecture image..."
    docker buildx build \
        --platform linux/amd64,linux/arm64 \
        --file "$DOCKERFILE" \
        --tag "$IMAGE_NAME:$TAG" \
        --tag "$IMAGE_NAME:latest" \
        --push \
        .
else
    docker build \
        --file "$DOCKERFILE" \
        --tag "$IMAGE_NAME:$TAG" \
        --tag "$IMAGE_NAME:latest" \
        .
fi

# Get image size
print_status "Image built successfully!"
print_status "Getting image size..."

IMAGE_SIZE=$(docker images --format "table {{.Size}}" "$IMAGE_NAME:$TAG" | tail -n 1)
print_success "Image size: $IMAGE_SIZE"

# Show image details
print_status "Image details:"
docker images "$IMAGE_NAME:$TAG"

# Show how to run the container
echo ""
print_success "Build completed!"
echo ""
print_status "To run the container:"
echo "  docker run -p 8080:8080 $IMAGE_NAME:$TAG"
echo ""
print_status "To run with environment variables:"
echo "  docker run -p 8080:8080 -e DATABASE_URL=postgres://... -e JWT_SECRET=... $IMAGE_NAME:$TAG"
echo ""
print_status "To run with .env file:"
echo "  docker run -p 8080:8080 --env-file .env $IMAGE_NAME:$TAG"
