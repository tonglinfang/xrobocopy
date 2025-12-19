#!/bin/bash
# Quick development build for current platform only

set -e

APP_NAME="xrobocopy"
VERSION="1.3.4"
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "dev")
DATE=$(date -u +%Y-%m-%d)

LDFLAGS="-X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$DATE"

echo "Building $APP_NAME (dev build)..."
echo "Version: $VERSION | Commit: $COMMIT | Date: $DATE"

mkdir -p bin

# Build for current platform
go build -ldflags "$LDFLAGS" -o "bin/$APP_NAME" ./cmd/$APP_NAME

echo "✓ Build complete: bin/$APP_NAME"
echo ""
echo "Test it:"
echo "  ./bin/$APP_NAME version"
echo "  ./bin/$APP_NAME --help"
