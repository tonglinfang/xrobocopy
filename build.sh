#!/bin/bash
# Build script for xrobocopy (Linux/macOS)

echo "Building xrobocopy for Linux..."

# Build for Linux AMD64
go build -o xrobocopy -ldflags="-s -w" .

if [ $? -eq 0 ]; then
    echo "Build successful: xrobocopy"
    echo ""
    echo "File size:"
    ls -lh xrobocopy
    chmod +x xrobocopy
else
    echo "Build failed!"
    exit 1
fi

echo ""
echo "Done!"
