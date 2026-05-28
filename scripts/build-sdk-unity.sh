#!/usr/bin/env bash
set -euo pipefail

# ============================================================
# build-sdk-unity.sh - Build distributable Unity SDK package
# ============================================================
# Usage: ./scripts/build-sdk-unity.sh [version]
# Example: ./scripts/build-sdk-unity.sh v1.0.0

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SDK_DIR="$PROJECT_ROOT/sdk/unity"
DIST_DIR="$PROJECT_ROOT/dist"
VERSION="${1:-v0.0.0-dev}"
PROTO_DIR="$PROJECT_ROOT/proto"

GRPC_TOOLS_VERSION="2.67.0"
TOOLS_CACHE_DIR="$PROJECT_ROOT/.cache/grpc-tools"

echo "=== Building Unity SDK ${VERSION} ==="

# ---- Detect architecture ----
# Grpc.Tools NuGet package may not have macosx_arm64 binaries.
# On Apple Silicon, fall back to macosx_x64 (runs via Rosetta 2).
ARCH=$(uname -m)
OS=$(uname -s)
if [ "$OS" = "Darwin" ]; then
  if [ "$ARCH" = "arm64" ] || [ "$ARCH" = "aarch64" ]; then
    PLATFORM_DIR="macosx_arm64"
  else
    PLATFORM_DIR="macosx_x64"
  fi
elif [ "$OS" = "Linux" ]; then
  if [ "$ARCH" = "aarch64" ] || [ "$ARCH" = "arm64" ]; then
    PLATFORM_DIR="linux_arm64"
  else
    PLATFORM_DIR="linux_x64"
  fi
else
  echo "Unsupported OS: $OS"; exit 1
fi

# ---- Step 1: Install/cache grpc_csharp_plugin ----
echo "[1/7] Ensuring gRPC C# tools are available..."

# Download Grpc.Tools if not already cached
if [ ! -d "$TOOLS_CACHE_DIR/tools" ]; then
  echo "  Downloading Grpc.Tools ${GRPC_TOOLS_VERSION}..."
  mkdir -p "$TOOLS_CACHE_DIR"
  NUPKG_FILE="$TOOLS_CACHE_DIR/grpc-tools.nupkg"
  curl -L -o "$NUPKG_FILE" \
    "https://www.nuget.org/api/v2/package/Grpc.Tools/${GRPC_TOOLS_VERSION}"
  unzip -o "$NUPKG_FILE" -d "$TOOLS_CACHE_DIR" > /dev/null 2>&1
fi

# Resolve the actual plugin path, falling back to x64 on macOS arm64
GRPC_CSHARP_PLUGIN="$TOOLS_CACHE_DIR/tools/$PLATFORM_DIR/grpc_csharp_plugin"
if [ ! -f "$GRPC_CSHARP_PLUGIN" ] && [ "$PLATFORM_DIR" = "macosx_arm64" ]; then
  echo "  No arm64 binary found, falling back to macosx_x64 (Rosetta 2)..."
  PLATFORM_DIR="macosx_x64"
  GRPC_CSHARP_PLUGIN="$TOOLS_CACHE_DIR/tools/$PLATFORM_DIR/grpc_csharp_plugin"
fi

chmod +x "$GRPC_CSHARP_PLUGIN" 2>/dev/null || true
# Remove macOS quarantine attribute if present
xattr -d com.apple.quarantine "$GRPC_CSHARP_PLUGIN" 2>/dev/null || true

if [ ! -x "$GRPC_CSHARP_PLUGIN" ]; then
  echo "  ERROR: grpc_csharp_plugin is not executable at $GRPC_CSHARP_PLUGIN"
  echo "  Try: chmod +x $GRPC_CSHARP_PLUGIN"
  echo "  Or:  xattr -d com.apple.quarantine $GRPC_CSHARP_PLUGIN"
  exit 1
fi
echo "  Using grpc_csharp_plugin at: $GRPC_CSHARP_PLUGIN"

# ---- Step 2: Clean previous generated C# code ----
echo "[2/7] Cleaning previous generated code..."
rm -rf "$SDK_DIR/GamePlatformSDK/Generated"
mkdir -p "$SDK_DIR/GamePlatformSDK/Generated"

# ---- Step 3: Download googleapis proto includes ----
echo "[3/7] Ensuring googleapis proto includes are available..."
GOOGLEAPIS_DIR="$TOOLS_CACHE_DIR/googleapis"
if [ ! -d "$GOOGLEAPIS_DIR/google/api" ]; then
  echo "  Downloading googleapis proto includes..."
  mkdir -p "$GOOGLEAPIS_DIR"
  GOOGLEAPIS_TMP="$TOOLS_CACHE_DIR/googleapis-tmp"
  mkdir -p "$GOOGLEAPIS_TMP"
  curl -L -o "$TOOLS_CACHE_DIR/googleapis.tar.gz" \
    "https://github.com/googleapis/googleapis/archive/refs/heads/master.tar.gz"
  tar xzf "$TOOLS_CACHE_DIR/googleapis.tar.gz" -C "$GOOGLEAPIS_TMP" --strip-components=1
  mkdir -p "$GOOGLEAPIS_DIR/google"
  cp -r "$GOOGLEAPIS_TMP/google/api" "$GOOGLEAPIS_DIR/google/"
  cp -r "$GOOGLEAPIS_TMP/google/rpc" "$GOOGLEAPIS_DIR/google/" 2>/dev/null || true
  rm -rf "$GOOGLEAPIS_TMP" "$TOOLS_CACHE_DIR/googleapis.tar.gz"
  echo "  googleapis protos cached at $GOOGLEAPIS_DIR"
else
  echo "  Using cached googleapis protos"
fi

# ---- Step 4: Generate C# protobuf + gRPC stubs ----
echo "[4/7] Generating C# stubs from proto files..."

PROTOC_BIN=$(which protoc)
GENERATED_OUT="$SDK_DIR/GamePlatformSDK/Generated"

# Generate for auth.proto
echo "  Generating auth/v1/auth.proto..."
$PROTOC_BIN \
  --proto_path="$PROTO_DIR" \
  --proto_path="$GOOGLEAPIS_DIR" \
  --csharp_out="$GENERATED_OUT" \
  --grpc_out="$GENERATED_OUT" \
  --grpc_opt=no_server \
  --plugin=protoc-gen-grpc="$GRPC_CSHARP_PLUGIN" \
  "$PROTO_DIR/auth/v1/auth.proto"

# Generate for game.proto
echo "  Generating game/v1/game.proto..."
$PROTOC_BIN \
  --proto_path="$PROTO_DIR" \
  --proto_path="$GOOGLEAPIS_DIR" \
  --csharp_out="$GENERATED_OUT" \
  --grpc_out="$GENERATED_OUT" \
  --grpc_opt=no_server \
  --plugin=protoc-gen-grpc="$GRPC_CSHARP_PLUGIN" \
  "$PROTO_DIR/game/v1/game.proto"

# Generate for admin.proto (admin.proto imports game.proto)
echo "  Generating admin/v1/admin.proto..."
$PROTOC_BIN \
  --proto_path="$PROTO_DIR" \
  --proto_path="$GOOGLEAPIS_DIR" \
  --csharp_out="$GENERATED_OUT" \
  --grpc_out="$GENERATED_OUT" \
  --grpc_opt=no_server \
  --plugin=protoc-gen-grpc="$GRPC_CSHARP_PLUGIN" \
  "$PROTO_DIR/admin/v1/admin.proto"

echo "  Generated files:"
find "$GENERATED_OUT" -name "*.cs" -type f | sort | while read -r f; do
  echo "    $(basename "$f")"
done

# ---- Step 5: Verify generated files exist ----
echo "[5/7] Verifying generated files..."
EXPECTED_FILES=(
  "Auth.cs"
  "AuthGrpc.cs"
  "Game.cs"
  "GameGrpc.cs"
  "Admin.cs"
  "AdminGrpc.cs"
)
MISSING=0
for f in "${EXPECTED_FILES[@]}"; do
  if ! find "$GENERATED_OUT" -name "$f" | grep -q .; then
    echo "  WARNING: Expected file '$f' not found"
    MISSING=$((MISSING + 1))
  fi
done
if [ $MISSING -gt 0 ]; then
  echo "  WARNING: $MISSING expected file(s) not found."
  echo "  Generated filenames may differ from expected. Check the file list above."
  echo "  Common alternatives: AuthReflection.cs, GameReflection.cs, etc."
fi

# ---- Step 6: Organize Unity package structure in dist/ ----
echo "[6/7] Organizing Unity package structure..."
DIST_NAME="GamePlatformSDK-Unity-${VERSION}"
DIST_PKG_DIR="$DIST_DIR/$DIST_NAME"
rm -rf "$DIST_PKG_DIR"
mkdir -p "$DIST_PKG_DIR/Runtime"
mkdir -p "$DIST_PKG_DIR/Runtime/Generated"
mkdir -p "$DIST_PKG_DIR/Plugins"
mkdir -p "$DIST_PKG_DIR/Example"

# Copy wrapper code to Runtime/
cp "$SDK_DIR/GamePlatformSDK/GamePlatformClient.cs"     "$DIST_PKG_DIR/Runtime/"
cp "$SDK_DIR/GamePlatformSDK/AuthService.cs"    "$DIST_PKG_DIR/Runtime/"
cp "$SDK_DIR/GamePlatformSDK/GameService.cs"    "$DIST_PKG_DIR/Runtime/"
cp "$SDK_DIR/GamePlatformSDK/GamePlatformError.cs"      "$DIST_PKG_DIR/Runtime/"
cp "$SDK_DIR/GamePlatformSDK/RetryPolicy.cs"    "$DIST_PKG_DIR/Runtime/"
cp "$SDK_DIR/GamePlatformSDK/GamePlatformInterceptor.cs" "$DIST_PKG_DIR/Runtime/"

# Copy generated C# stubs to Runtime/Generated/
cp "$GENERATED_OUT"/*.cs "$DIST_PKG_DIR/Runtime/Generated/"

# Copy example
cp "$SDK_DIR/Example/Example.cs" "$DIST_PKG_DIR/Example/"

# Create GamePlatformSDK.asmdef
cat > "$DIST_PKG_DIR/GamePlatformSDK.asmdef" << 'ASMDEF'
{
    "name": "GamePlatformSDK",
    "rootNamespace": "GamePlatform.SDK",
    "references": [],
    "includePlatforms": [],
    "excludePlatforms": [],
    "allowUnsafeCode": false,
    "overrideReferences": true,
    "precompiledReferences": [
        "Google.Protobuf.dll",
        "Grpc.Core.Api.dll",
        "Grpc.Net.Client.dll",
        "System.Buffers.dll",
        "System.Memory.dll",
        "System.Runtime.CompilerServices.Unsafe.dll"
    ],
    "autoReferenced": true,
    "defineConstraints": [],
    "versionDefines": [],
    "noEngineReferences": true
}
ASMDEF

# Create link.xml for IL2CPP support
cat > "$DIST_PKG_DIR/link.xml" << 'LINKXML'
<linker>
    <assembly fullname="Google.Protobuf" preserve="all"/>
    <assembly fullname="Grpc.Core.Api" preserve="all"/>
    <assembly fullname="Grpc.Net.Client" preserve="all"/>
    <assembly fullname="GamePlatformSDK" preserve="all"/>
</linker>
LINKXML

# Create package.json for Unity Package Manager
cat > "$DIST_PKG_DIR/package.json" << PKGJSON
{
    "name": "com.gameplatform.sdk",
    "version": "${VERSION#v}",
    "displayName": "Game Platform SDK",
    "description": "C# client SDK for the Game Platform gRPC API. Provides async/await API with automatic token management, retry, and structured error handling.",
    "unity": "2021.3",
    "keywords": ["gameplatform", "grpc", "sdk", "platform", "game"],
    "author": {
        "name": "Game Platform Team"
    },
    "dependencies": {}
}
PKGJSON

# Copy README
cp "$SDK_DIR/README.md" "$DIST_PKG_DIR/"

# ---- Step 7: Create DEPENDENCIES.md ----
echo "[7/7] Creating dependency documentation..."
cat > "$DIST_PKG_DIR/DEPENDENCIES.md" << 'DEPSDOC'
# Required NuGet Dependencies

The GamePlatformSDK requires the following NuGet DLLs to be placed in the `Plugins/` directory.

## Required Packages

| Package | Version | Purpose |
|---------|---------|---------|
| Google.Protobuf | >= 3.28.0 | Protobuf serialization runtime |
| Grpc.Net.Client | >= 2.67.0 | gRPC client for .NET |
| Grpc.Core.Api | >= 2.67.0 | gRPC core abstractions |

## Installation Methods

### Method 1: NuGetForUnity (Recommended)

1. Install [NuGetForUnity](https://github.com/GlitchEnzo/NuGetForUnity) in your Unity project
2. Open NuGet Package Manager (menu: NuGet > Manage NuGet Packages)
3. Search for and install:
   - `Google.Protobuf`
   - `Grpc.Net.Client`

### Method 2: Manual DLL Download

1. Download the NuGet packages from nuget.org:
   - https://www.nuget.org/packages/Google.Protobuf
   - https://www.nuget.org/packages/Grpc.Net.Client
   - https://www.nuget.org/packages/Grpc.Core.Api
2. Rename `.nupkg` to `.zip` and extract
3. Copy the `lib/netstandard2.1/*.dll` files to `Assets/Plugins/GamePlatformSDK/Plugins/`

### Method 3: dotnet CLI

```bash
mkdir /tmp/gameplatform-deps && cd /tmp/gameplatform-deps
dotnet new console
dotnet add package Google.Protobuf
dotnet add package Grpc.Net.Client
dotnet add package Grpc.Core.Api
dotnet restore
# DLLs will be in ~/.nuget/packages/
# Copy the netstandard2.1 or net6.0 DLLs to Unity Plugins/ folder
```

## DLL List

After installation, the `Plugins/` directory should contain at minimum:

```
Plugins/
  Google.Protobuf.dll
  Grpc.Core.Api.dll
  Grpc.Net.Client.dll
  System.Buffers.dll          (if targeting .NET Standard 2.0)
  System.Memory.dll           (if targeting .NET Standard 2.0)
  System.Runtime.CompilerServices.Unsafe.dll
```
DEPSDOC

echo ""
echo "=== Unity SDK ${VERSION} built successfully ==="
echo "  Directory: $DIST_PKG_DIR"
echo ""
echo "  Package structure:"
find "$DIST_PKG_DIR" -type f | sort | while read -r f; do
  echo "    $(echo "$f" | sed "s|$DIST_PKG_DIR/||")"
done
echo ""
echo "  To import into Unity:"
echo "    1. Copy the '$DIST_NAME/' directory to Assets/Plugins/GamePlatformSDK/"
echo "    2. Install NuGet dependencies (see DEPENDENCIES.md)"
echo "    3. Done! Use 'using GamePlatform.SDK;' in your scripts."
