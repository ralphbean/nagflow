#!/bin/bash
# Smoke test for NagFlow
# This script performs basic runtime validation to catch bugs that compile-time checks miss

set -e

echo "🧪 NagFlow Smoke Test"
echo "===================="
echo ""

# Check prerequisites
echo "1. Checking prerequisites..."
if ! command -v gh &> /dev/null; then
    echo "   ⚠️  WARNING: gh CLI not found - some tests will be skipped"
    GH_AVAILABLE=false
else
    echo "   ✓ gh CLI found"
    GH_AVAILABLE=true
fi

if ! command -v ./nagflow &> /dev/null; then
    echo "   ✗ ERROR: ./nagflow binary not found. Run 'go build' first."
    exit 1
fi
echo "   ✓ nagflow binary found"
echo ""

# Test 1: Help command
echo "2. Testing --help..."
if ./nagflow --help > /dev/null 2>&1; then
    echo "   ✓ Help command works"
else
    echo "   ✗ FAIL: Help command failed"
    exit 1
fi
echo ""

# Test 2: Version/help output content
echo "3. Validating help output content..."
HELP_OUTPUT=$(./nagflow --help 2>&1)
if echo "$HELP_OUTPUT" | grep -q "all your open pull requests across all repositories"; then
    echo "   ✓ Help text mentions cross-repository functionality"
else
    echo "   ✗ FAIL: Help text missing cross-repo description"
    exit 1
fi
echo ""

# Test 3: Invalid config handling
echo "4. Testing invalid config handling..."
if ./nagflow --config /nonexistent/config.yml 2>&1 | grep -q "failed to load configuration"; then
    echo "   ✓ Invalid config handled gracefully"
else
    echo "   ⚠️  WARNING: Config error handling may need review"
fi
echo ""

# Test 4: Real GitHub API call (if gh is available and authenticated)
if [ "$GH_AVAILABLE" = true ]; then
    echo "5. Testing real GitHub API integration..."

    # Check if authenticated
    if gh auth status &> /dev/null; then
        echo "   ✓ gh CLI authenticated"

        # Try to run nagflow with JSON output (less verbose, easier to parse)
        echo "   → Running nagflow with real GitHub data (JSON mode)..."

        # Capture output and errors separately
        OUTPUT=$(./nagflow --output json 2>&1)
        EXIT_CODE=$?

        # Check for the JSON unmarshaling error that was reported
        if echo "$OUTPUT" | grep -q "json: cannot unmarshal"; then
            echo "   ✗ FAIL: JSON unmarshaling error detected!"
            echo "   Error output:"
            echo "$OUTPUT" | grep "json: cannot unmarshal" | head -5
            exit 1
        fi

        # Check for other warnings
        WARNING_COUNT=$(echo "$OUTPUT" | grep -c "Warning:" || true)
        if [ "$WARNING_COUNT" -gt 0 ]; then
            echo "   ⚠️  WARNINGS detected: $WARNING_COUNT warnings"
            echo "   First few warnings:"
            echo "$OUTPUT" | grep "Warning:" | head -3
            echo ""
            echo "   Consider investigating these warnings."
        else
            echo "   ✓ No warnings detected"
        fi

        # Validate JSON output format if requested
        if echo "$OUTPUT" | grep -q "^\[" || echo "$OUTPUT" | grep -q "^{"; then
            echo "   ✓ Valid JSON output format"
        elif echo "$OUTPUT" | grep -q "No pull requests found"; then
            echo "   ✓ No PRs found (valid response)"
        else
            echo "   ℹ️  Output may not be JSON (exit code: $EXIT_CODE)"
        fi
    else
        echo "   ⚠️  SKIP: gh CLI not authenticated - run 'gh auth login'"
    fi
else
    echo "5. SKIP: gh CLI not available"
fi
echo ""

echo "===================="
echo "✅ Smoke test complete!"
echo ""
echo "Note: This is a basic smoke test. Run full integration tests with:"
echo "  go test ./tests/integration/... -v"
