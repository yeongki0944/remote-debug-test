#!/bin/bash

echo "🔨 Building with debug mode..."
echo "================================"

# 디버그 모드 빌드
go build -tags=debugger -gcflags=all=-N -gcflags=all=-l -o app-debug

if [ $? -eq 0 ]; then
    echo "✅ Debug build completed: ./app-debug"
    echo ""
    echo "To run with delve:"
    echo "  dlv exec ./app-debug --headless --listen=:2345 --api-version=2 --accept-multiclient"
    echo ""
    echo "Or run directly:"
    echo "  ./app-debug"
else
    echo "❌ Build failed"
    exit 1
fi

echo ""
echo "🏭 Building production mode..."
echo "================================"

# 프로덕션 모드 빌드
go build -o app

if [ $? -eq 0 ]; then
    echo "✅ Production build completed: ./app"
    echo ""
    echo "To run:"
    echo "  ./app"
else
    echo "❌ Build failed"
    exit 1
fi
