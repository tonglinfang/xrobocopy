#!/bin/bash
# Updates critical dependencies for cross-platform builds
# Run this script if you encounter build errors like "undefined: unix.CPUSet"

set -e

# Change to project root
cd "$(dirname "$0")/.."

echo "Updating critical system dependencies..."
echo "========================================"

# Update system libraries (critical for cross-platform builds)
echo "Updating golang.org/x/sys..."
go get golang.org/x/sys@latest

echo "Updating golang.org/x/net..."
go get golang.org/x/net@latest

echo "Updating golang.org/x/term..."
go get golang.org/x/term@latest

# Clean up and verify
echo "Running go mod tidy..."
go mod tidy

echo ""
echo "Verifying dependency resolution..."
if go list -m all > /dev/null 2>&1; then
    echo "✓ Dependencies updated successfully!"
    echo ""
    echo "You can now run the build scripts:"
    echo "  ./scripts/build.sh"
else
    echo "✗ Dependency verification failed"
    echo "Please check the error messages above"
    exit 1
fi
