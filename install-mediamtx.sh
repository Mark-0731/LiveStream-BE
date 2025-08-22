#!/bin/bash

echo "🎥 Installing MediaMTX for macOS..."

# Create temp directory
mkdir -p ./temp

# Detect architecture
ARCH=$(uname -m)
if [ "$ARCH" = "arm64" ]; then
    DOWNLOAD_ARCH="arm64"
else
    DOWNLOAD_ARCH="amd64"
fi

echo "🔍 Detected architecture: $ARCH -> using $DOWNLOAD_ARCH"

# Download MediaMTX for macOS (Darwin)
echo "📥 Downloading MediaMTX..."
DOWNLOAD_URL="https://github.com/bluenviron/mediamtx/releases/download/v1.5.1/mediamtx_v1.5.1_darwin_${DOWNLOAD_ARCH}.tar.gz"
echo "URL: $DOWNLOAD_URL"

curl -L "$DOWNLOAD_URL" -o ./temp/mediamtx.tar.gz

# Check if download was successful
if [ ! -f "./temp/mediamtx.tar.gz" ] || [ ! -s "./temp/mediamtx.tar.gz" ]; then
    echo "❌ Download failed! Trying alternative method..."
    
    # Try with a specific version
    echo "📥 Trying direct download..."
    curl -L "https://github.com/bluenviron/mediamtx/releases/download/v1.5.1/mediamtx_v1.5.1_darwin_amd64.tar.gz" -o ./temp/mediamtx.tar.gz
    
    if [ ! -f "./temp/mediamtx.tar.gz" ] || [ ! -s "./temp/mediamtx.tar.gz" ]; then
        echo "❌ Download still failed! Let's try manual installation..."
        echo ""
        echo "Please download MediaMTX manually:"
        echo "1. Go to: https://github.com/bluenviron/mediamtx/releases/latest"
        echo "2. Download: mediamtx_v1.5.1_darwin_amd64.tar.gz (or arm64 for M1/M2 Mac)"
        echo "3. Extract it and copy 'mediamtx' binary to this directory"
        echo ""
        rm -rf ./temp
        exit 1
    fi
fi

# Extract the archive
echo "📦 Extracting MediaMTX..."
cd ./temp

# Check file type
file mediamtx.tar.gz

tar -xzf mediamtx.tar.gz

# Check if extraction was successful
if [ ! -f "mediamtx" ]; then
    echo "❌ Extraction failed! Let's see what's in the archive..."
    ls -la
    echo ""
    echo "Trying different extraction method..."
    tar -tf mediamtx.tar.gz
    exit 1
fi

# Move mediamtx binary to current directory
echo "📁 Installing MediaMTX..."
mv mediamtx ../mediamtx
chmod +x ../mediamtx

# Clean up
cd ..
rm -rf ./temp

echo "✅ MediaMTX installed successfully!"
echo "📍 Location: $(pwd)/mediamtx"

# Test installation
if [ -f "./mediamtx" ]; then
    echo "🧪 Testing MediaMTX installation..."
    ./mediamtx --help | head -5
    echo ""
    echo "🎉 MediaMTX is ready to use!"
    echo "Run: ./start-mediamtx.sh to start the server"
else
    echo "❌ Installation failed!"
    exit 1
fi