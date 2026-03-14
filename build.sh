#!/bin/bash

# pi-agent-id Build Script
# Builds the wallet extension as a single binary for multiple platforms

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BUILD_DIR="$SCRIPT_DIR/bin"
VERSION="${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo 'dev')}"

echo "🔨 Building pi-agent-id v$VERSION..."
echo ""

# Ensure Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Error: Go is not installed"
    echo "Please install Go 1.21 or later: https://golang.org/dl/"
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | grep -o 'go[0-9.]*' | head -1)
echo "📦 Go version: $GO_VERSION"

# Create build directory
mkdir -p "$BUILD_DIR"

# Build flags for optimization and size
LDFLAGS="-ldflags '-X main.Version=$VERSION -s -w'"

# Determine current platform
CURRENT_OS=$(go env GOOS)
CURRENT_ARCH=$(go env GOARCH)

echo "🖥️  Current platform: $CURRENT_OS/$CURRENT_ARCH"
echo ""

# Function to build for a platform
build_platform() {
    local os=$1
    local arch=$2
    local suffix=$3
    
    echo "  Building for $os/$arch..."
    
    local output="$BUILD_DIR/pi-agent-id$suffix"
    
    if GOOS="$os" GOARCH="$arch" go build -ldflags "-X main.Version=$VERSION -s -w" -o "$output" main.go; then
        local size=$(du -h "$output" 2>/dev/null | cut -f1)
        echo "    ✅ Built: pi-agent-id$suffix ($size)"
    else
        echo "    ❌ Failed to build for $os/$arch"
        return 1
    fi
}

# Build for current platform first
echo "🚀 Building for current platform..."
build_platform "$CURRENT_OS" "$CURRENT_ARCH" ""

# Build for other platforms if --all flag is passed
if [ "$1" == "--all" ]; then
    echo ""
    echo "🌍 Building for all platforms..."
    
    # Linux
    build_platform "linux" "amd64" "-linux-amd64"
    build_platform "linux" "arm64" "-linux-arm64"
    
    # Windows
    build_platform "windows" "amd64" "-windows-amd64.exe"
    
    # macOS
    build_platform "darwin" "amd64" "-darwin-amd64"
    build_platform "darwin" "arm64" "-darwin-arm64"
fi

echo ""
echo "✨ Build complete!"
echo ""
echo "📁 Binaries are in: $BUILD_DIR/"
echo ""
echo "💡 To install globally:"
echo "   sudo cp $BUILD_DIR/pi-agent-id /usr/local/bin/"
echo ""
echo "💡 To use as pi extension:"
echo "   pi skill add pi-agent-id $BUILD_DIR/pi-agent-id"
