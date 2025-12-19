#!/bin/bash
set -e

APP_NAME="xrobocopy"
VERSION="1.3.4"

# Get Git commit hash (short)
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "none")

# Get build date in ISO 8601 format
DATE=$(date -u +%Y-%m-%d)

# Build ldflags for version injection
LDFLAGS="-X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$DATE"

echo "Building $APP_NAME v$VERSION (commit: $COMMIT, date: $DATE)"
echo "=================================================="

# Create bin directory if it doesn't exist
mkdir -p bin

# Build for multiple platforms
platforms=(
    "linux/amd64"
    "linux/arm64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
    "windows/arm64"
)

for platform in "${platforms[@]}"; do
    IFS='/' read -r GOOS GOARCH <<< "$platform"

    OUTPUT="bin/${APP_NAME}-${GOOS}-${GOARCH}"
    if [ "$GOOS" = "windows" ]; then
        OUTPUT="${OUTPUT}.exe"
    fi

    echo "Building for $GOOS/$GOARCH..."
    GOOS=$GOOS GOARCH=$GOARCH go build -ldflags "$LDFLAGS" -o "$OUTPUT" ./cmd/$APP_NAME

    if [ $? -eq 0 ]; then
        echo "  ✓ $OUTPUT"
    else
        echo "  ✗ Failed to build for $GOOS/$GOARCH"
        exit 1
    fi
done

echo "=================================================="
echo "Build completed successfully!"
echo ""
echo "Binaries available in ./bin/"
ls -lh bin/
