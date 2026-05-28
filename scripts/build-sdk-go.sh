#!/usr/bin/env bash
set -euo pipefail

# ============================================================
# build-sdk-go.sh - Build distributable Go SDK package
# ============================================================
# Usage: ./scripts/build-sdk-go.sh [version]
# Example: ./scripts/build-sdk-go.sh v1.0.0

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SDK_DIR="$PROJECT_ROOT/sdk/go"
DIST_DIR="$PROJECT_ROOT/dist"
VERSION="${1:-v0.0.0-dev}"

echo "=== Building Go SDK ${VERSION} ==="

# Step 1: Clean previous generated proto code in SDK
echo "[1/6] Cleaning previous generated code..."
rm -rf "$SDK_DIR/proto"
mkdir -p "$SDK_DIR/proto"

# Step 2: Generate proto code into SDK directory
echo "[2/6] Generating proto code into sdk/go/proto/..."
cd "$PROJECT_ROOT/proto"
buf generate --template buf.gen.sdk-go.yaml
echo "  Generated files:"
find "$SDK_DIR/proto" -name "*.go" -type f | sort | while read -r f; do
  echo "    $(echo "$f" | sed "s|$SDK_DIR/||")"
done

# Step 3: Ensure go.mod has no replace directives
echo "[3/6] Validating go.mod..."
cd "$SDK_DIR"
if grep -q "^replace " go.mod; then
  echo "  ERROR: go.mod contains replace directive(s). SDK must be standalone."
  echo "  Remove replace directives from sdk/go/go.mod before building."
  exit 1
fi

# Step 4: Run go mod tidy to sync dependencies
echo "[4/6] Running go mod tidy..."
cd "$SDK_DIR"
go mod tidy

# Step 5: Verify compilation
echo "[5/6] Verifying compilation..."
cd "$SDK_DIR"
go build ./...
echo "  Compilation successful!"

# Step 6: Create distributable package
echo "[6/6] Creating distributable package..."
DIST_NAME="game-platform-sdk-go-${VERSION}"
DIST_PKG_DIR="$DIST_DIR/$DIST_NAME"
rm -rf "$DIST_PKG_DIR"
mkdir -p "$DIST_PKG_DIR"

# Copy SDK files (excluding test files and build artifacts)
rsync -av --exclude='.DS_Store' --exclude='*_test.go' \
  "$SDK_DIR/" "$DIST_PKG_DIR/"

# Create tarball
cd "$DIST_DIR"
tar -czf "${DIST_NAME}.tar.gz" "$DIST_NAME"
echo ""
echo "=== Go SDK ${VERSION} built successfully ==="
echo "  Directory: $DIST_PKG_DIR"
echo "  Tarball:   $DIST_DIR/${DIST_NAME}.tar.gz"
echo ""
echo "Game companies can use this SDK via:"
echo "  go get github.com/lagneid/game-platform/sdk/go@${VERSION}"
echo ""
echo "Or extract the tarball and use as a local module:"
echo "  tar xzf ${DIST_NAME}.tar.gz"
echo "  # In their go.mod:"
echo "  # replace github.com/lagneid/game-platform/sdk/go => ./path/to/${DIST_NAME}"
