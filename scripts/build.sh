#!/bin/bash
set -e

# Change to project root (parent of scripts directory)
cd "$(dirname "$0")/.."

# ===== LOAD SIGNATURE CONFIGURATION =====
if [ -f .buildinfo ]; then
    # Source the configuration file (skip comments and empty lines)
    while IFS='=' read -r key value; do
        # Skip comments and empty lines
        if [[ ! "$key" =~ ^#.* ]] && [ -n "$key" ]; then
            # Remove leading/trailing whitespace
            key=$(echo "$key" | xargs)
            value=$(echo "$value" | xargs)
            # Export the variable
            export "$key=$value"
        fi
    done < .buildinfo
else
    echo "ERROR: .buildinfo not found. Please create it with signature information."
    exit 1
fi

# ===== DEPENDENCY CHECK =====
echo "Checking dependencies..."
if ! go mod download 2>/dev/null; then
    echo "ERROR: Failed to download dependencies"
    exit 1
fi

if ! go list -m all > /dev/null 2>&1; then
    echo "ERROR: Dependency resolution failed"
    echo "HINT: Run './scripts/fix_deps.sh' to update critical dependencies"
    exit 1
fi

# ===== BUILD CONFIGURATION =====
# Get Git commit hash (short)
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "none")

# Get build date in ISO 8601 format
DATE=$(date -u +%Y-%m-%d)

# Build ldflags for version injection (including signature info)
LDFLAGS="-X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$DATE -X main.author=$AUTHOR -X main.license=$LICENSE -X main.homepage=$HOMEPAGE"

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
    CGO_ENABLED=0 GOOS=$GOOS GOARCH=$GOARCH go build -ldflags "$LDFLAGS" -o "$OUTPUT" ./cmd/$APP_NAME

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
