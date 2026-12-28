#!/usr/bin/env bash
# Build the universal (arm64 + x86_64) macOS client on a Mac with the Xcode
# Command Line Tools and Go 1.27.5. The client always runs OpenGL 3.3 there.
#
# Output: build/macos/Shaiya GX.app, a single universal executable. Put the
# data folder beside the app (not inside it). GX_ICON_DIR may name a folder
# with 16.png, 32.png and 48.png to give the app its icon.
set -euo pipefail

if [[ "$(uname -s)" != Darwin ]]; then
  echo 'Build the macOS client on a Mac with the Xcode Command Line Tools.' >&2
  exit 1
fi
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=local
command -v go >/dev/null || { echo 'Go 1.27.5 is required.' >&2; exit 1; }

sdk="$(xcrun --sdk macosx --show-sdk-path)"
cc="$(xcrun --find clang)"
output="$PWD/build/macos"
mkdir -p "$output"
stage="$(mktemp -d "$output/.gx-app-XXXXXXXX")"
trap 'rm -rf -- "$stage"' EXIT
mkdir -p "$stage/slices" "$stage/Shaiya GX.app/Contents/MacOS" "$stage/Shaiya GX.app/Contents/Resources"

build_slice() { # goarch clang-arch
  CGO_ENABLED=1 GOOS=darwin GOARCH="$1" SDKROOT="$sdk" MACOSX_DEPLOYMENT_TARGET=13.0 \
    CC="$cc -arch $2" CGO_CFLAGS="-mmacosx-version-min=13.0" CGO_LDFLAGS="-mmacosx-version-min=13.0" \
    go build -trimpath -o "$stage/slices/$1" ./cmd/shaiya
}
build_slice arm64 arm64
build_slice amd64 x86_64
app="$stage/Shaiya GX.app"
lipo -create "$stage/slices/arm64" "$stage/slices/amd64" -output "$app/Contents/MacOS/Shaiya GX"
lipo -archs "$app/Contents/MacOS/Shaiya GX" | grep -q arm64
lipo -archs "$app/Contents/MacOS/Shaiya GX" | grep -q x86_64

if [[ -n "${GX_ICON_DIR:-}" && -f "$GX_ICON_DIR/48.png" ]]; then
  set_dir="$stage/gx.iconset"
  mkdir -p "$set_dir"
  src="$GX_ICON_DIR/48.png"
  for size in 16 32 64 128 256 512; do
    sips -z "$size" "$size" "$src" --out "$set_dir/icon_${size}x${size}.png" >/dev/null
    sips -z $((size * 2)) $((size * 2)) "$src" --out "$set_dir/icon_${size}x${size}@2x.png" >/dev/null
  done
  iconutil -c icns "$set_dir" -o "$app/Contents/Resources/GX.icns"
fi

cat > "$app/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleExecutable</key><string>Shaiya GX</string>
  <key>CFBundleIdentifier</key><string>org.shaiyagx.client</string>
  <key>CFBundleName</key><string>Shaiya GX</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleIconFile</key><string>GX</string>
  <key>LSMinimumSystemVersion</key><string>13.0</string>
  <key>NSHighResolutionCapable</key><true/>
  <key>LSApplicationCategoryType</key><string>public.app-category.games</string>
</dict>
</plist>
PLIST
plutil -lint "$app/Contents/Info.plist"
codesign --force --sign - "$app"
codesign --verify "$app"

rm -rf "$output/Shaiya GX.app"
mv "$app" "$output/Shaiya GX.app"
ditto -c -k --keepParent "$output/Shaiya GX.app" "$output/gx-client-macos-universal.zip"
printf '%s\n' "$output/Shaiya GX.app"
