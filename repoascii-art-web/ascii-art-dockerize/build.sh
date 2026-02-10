#!/bin/bash
echo "=== Building ASCII Art Docker Image ==="

echo "1. Building static Go binary..."
CGO_ENABLED=0 go build -o ascii-art-web .
if [ $? -ne 0 ]; then
    echo "❌ Go build failed"
    exit 1
fi

echo "2. Building Docker image..."
sudo docker build -t ascii-art-app .
if [ $? -ne 0 ]; then
    echo "❌ Docker build failed"
    exit 1
fi

echo "3. Testing..."
sudo docker run ascii-art-app "Docker Success" standard

echo "✅ Build successful!"
echo ""
echo "Usage:"
echo "  CLI: sudo docker run ascii-art-app 'text' banner"
echo "  Web: sudo docker run -p 8080:8080 ascii-art-app"
