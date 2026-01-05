#!/bin/bash
# Cross-platform build script with signature injection
set -e  # Exit on error

# Ensure we are in the project root
cd "$(dirname "$0")કર્"

# ===== LOAD SIGNATURE CONFIGURATION =====
if [ -f .buildinfo ]; then
    # Source the configuration file
    # We use a loop to avoid exporting comments or empty lines
    while IFS='=' read -r key value; do
        if [[ ! "$key" =~ ^#.* ]] && [ -n "$key" ]; then
            key=$(echo "$key" | xargs)
            value=$(echo "$value" | xargs)
            export "$key=$value"
        fi
    done < .buildinfo
    echo "[OK] Loaded configuration from .buildinfo"
else
    echo "[ERROR] .buildinfo not found. Please create it with signature information."
    exit 1
fi

# ===== DEPENDENCY CHECK =====
echo "[INFO] Checking dependencies..."
if ! go mod download 2>/dev/null; then
    echo "[ERROR] Failed to download dependencies"
    exit 1
fi

if ! go list -m all > /dev/null 2>&1; then
    echo "[ERROR] Dependency resolution failed"
    echo "HINT: Run './scripts/fix_deps.sh' to update critical dependencies"
    exit 1
fi

# ===== BUILD CONFIGURATION =====
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE=$(date -u +%Y-%m-%d)

LDFLAGS="-X main.version=$VERSION \
         -X main.commit=$COMMIT \
         -X main.date=$DATE \
         -X main.author=$AUTHOR \
         -X main.license=$LICENSE"

BUILD_FLAGS="${BUILD_FLAGS:--trimpath}"  # Default to reproducible builds

echo "[INFO] Building $APP_NAME v$VERSION (commit: $COMMIT, date: $DATE)"
echo "=================================================="

mkdir -p bin

# ===== MULTI-PLATFORM BUILDS =====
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

    echo "  → Building for $GOOS/$GOARCH..."
    CGO_ENABLED=0 GOOS=$GOOS GOARCH=$GOARCH \
        go build ${BUILD_FLAGS} -ldflags "$LDFLAGS" -o "$OUTPUT" ./cmd/$APP_NAME

    if [ $? -eq 0 ]; then
        echo "    [OK] $OUTPUT"
    else
        echo "    [ERROR] Failed to build for $GOOS/$GOARCH"
        exit 1
    fi
done

echo "=================================================="
echo "[OK] Build completed successfully!"
echo ""
echo "Binaries available in ./bin/"
ls -lh bin/
