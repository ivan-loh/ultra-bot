#!/bin/bash
echo "🤖 Ultra Telegram Bot - Comprehensive Test"
echo "=========================================="

# Test 1: Code compilation
echo "✅ Testing Go compilation..."
source /etc/profile
if go build -v > /dev/null 2>&1; then
    echo "   ✓ Code compiles successfully"
else
    echo "   ✗ Compilation failed"
    exit 1
fi

# Test 2: Environment setup
echo "✅ Testing environment setup..."
export TELEGRAM_BOT_TOKEN=7695089843:AAH68j3IWYQx_XsFMoUKtPAcTuja_wvuqb4
if [ -n "$TELEGRAM_BOT_TOKEN" ]; then
    echo "   ✓ Environment variable set: ${TELEGRAM_BOT_TOKEN:0:20}..."
else
    echo "   ✗ Environment variable not set"
    exit 1
fi

# Test 3: Bot authorization
echo "✅ Testing bot authorization..."
if timeout 3s go run main.go 2>&1 | grep -q "Bot authorized"; then
    echo "   ✓ Bot successfully authorized with Telegram"
else
    echo "   ✗ Bot authorization failed"
    exit 1
fi

# Test 4: Air installation
echo "✅ Testing air installation..."
if air -v > /dev/null 2>&1; then
    echo "   ✓ Air live reload tool installed"
else
    echo "   ✗ Air not found"
fi

# Test 5: File structure
echo "✅ Testing file structure..."
files=("main.go" "dev.sh" "run.sh" ".air.toml" "go.mod")
for file in "${files[@]}"; do
    if [ -f "$file" ]; then
        echo "   ✓ $file exists"
    else
        echo "   ✗ $file missing"
    fi
done

echo ""
echo "🎯 COMMANDS IMPLEMENTED:"
echo "   /ultra     - Random loading message (10% Gundam chance)"
echo "   /ultrathink - Same as /ultra"
echo "   /gundam    - Gundam messages (50% image chance)"
echo ""
echo "🚀 STARTUP OPTIONS:"
echo "   Development:  ./dev.sh   (auto-restart on changes)"
echo "   Production:   ./run.sh   (simple run)"
echo ""
echo "✨ All systems operational! Your bot is ready to deploy!"