#!/bin/bash
echo "Updating Go dependencies..."
go mod tidy
if [ $? -eq 0 ]; then
    echo "✓ Dependencies updated successfully!"
else
    echo "✗ Failed to update dependencies"
    exit 1
fi
