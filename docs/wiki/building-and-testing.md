# Building, testing and packaging GX

Commands that use maintenance scripts refer to the [archived maintenance checkout](https://github.com/Spelunkern/Shaiya-GX/tree/c09edbcca1898f3d5865b7feaf56eeca0e16bee4).
Run commands from the repository root unless noted. Client and server share the root `go.mod` / `go.sum`; `server/` has no separate Go module or Git repository. Go 1.27.5 is the tested toolchain. Confirm the version with `go version` and use the toolchain for your target architecture.

## Linux

Install Go, GCC, pkg-config, Vulkan, X11, Wayland and ALSA development libraries. For Debian/Ubuntu:

```sh
sudo apt-get install build-essential pkg-config libvulkan-dev libegl-dev mesa-vulkan-drivers xorg-dev libwayland-dev libxkbcommon-dev libasound2-dev
./tools/build.sh
```

The script runs vet and unit tests. It produces `build/client/Shaiya GX`, the client
utilities in `build/` and the three GX Server programs in `server/build/`.
Use `./tools/build.sh --client` to build only the game. The Linux build uses
the GLFW `vulkan` build tag. Set `GX_CLIENT_OUTPUT` to choose a destination.

## FreeBSD (server only)

GX Server officially supports FreeBSD amd64. Install Go 1.27.5 from the
[Go downloads](https://go.dev/dl/) if the FreeBSD package repository does not
yet provide that version, and ensure `go version` selects it. From a source
checkout, run:

```sh
./server/tools/build.sh
```

This builds `server/build/gx_login`, `gx_world` and `gx_console` natively
without CGO. It does not build the graphical client. No prebuilt FreeBSD
archives are published. See [FreeBSD operations](server-operations.md#freebsd-server-builds-and-service)
for deployment and the optional service. FreeBSD 15.2 amd64 has been tested;
other BSD systems and architectures are not covered by this support claim.

## macOS

Releases include universal (Apple silicon and Intel) macOS builds of the client
and GX Server, for macOS 13 or later. They are built on a GitHub runner with
`.github/workflows/macos.yml`.

To build on a Mac with the Xcode Command Line Tools and Go 1.27.5, run
`./tools/build-macos.sh` for the client and `./server/tools/build.sh` for GX
Server.

The client is one `Shaiya GX.app`. macOS has no Vulkan driver, so it always runs
OpenGL 3.3, and the Vulkan-only tools (`-vk-check`, the Studio map preview) are
not available. Put the `data` folder beside the app, not inside it.

The apps and programs are ad-hoc signed and not notarized, so macOS blocks a
downloaded copy. After extracting, remove the quarantine mark from the folder:

```sh
xattr -dr com.apple.quarantine "/path/to/the/extracted/folder"
```

## Windows (native)

Install Go 1.27.5 amd64 and MSYS2 UCRT64. Install `mingw-w64-ucrt-x86_64-gcc`
in the UCRT64 shell, then put Go and the UCRT64 `bin` directory on your
PowerShell PATH.

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File tools/build.ps1
```

The script builds `build/client/Shaiya GX.exe`, the client utilities in
`build/` and GX Server in `server/build/`.

## Graphics and runtime requirements

The Vulkan client requires Vulkan 1.3 with dynamic rendering and synchronization2. The OpenGL 3.3 compatibility mode needs an OpenGL 3.3 core profile context.

The client embeds its SPIR-V shaders. Regenerate them after shader changes with
`go generate ./internal/render/shaders` and `glslc` on PATH.

Run `'./build/client/Shaiya GX' -vk-check` on Linux or
`& '.\build\client\Shaiya GX.exe' -vk-check` in PowerShell to verify device
startup and sprite rendering without game artwork. Add `-vk-validation`
when the Khronos validation layer is installed. Older `API` and
`GRAPHICS_API` entries are ignored when loading `CONFIG.INI` and omitted
when saving it.

GX Server's terminal console, login and world services are built with CGO=0.
Run `build/gx_console[.exe]` and enter `start` or `stop`.
Closing the console leaves services running.

## Local verification

Run from the repository root:

```sh
go vet -tags vulkan ./...
```

Automated tests are maintained locally, as are packaging, font preparation and
additional verification tools.

## External font package

The client loads fonts from `data/fonts/`. Published client packages include
the fonts, coverage manifest and licenses. For a source-built client, extract
the [versioned font archive](https://github.com/Spelunkern/Shaiya-GX/releases/tag/gx-fonts-v1)
into your client's `data/fonts/` directory.

## Local assets and graphics checks

When reporting a client problem, include `logs/client.log`. The header records
the build, OS, CPU and physical RAM. The log records the API after successful
graphics initialization. Run with `-verbose` for detailed startup diagnostics.

Place the converted loose `data/` directory beside the Shaiya GX executable, or set `SHAIYA_DATA` / `-data` to that directory. The game no longer reads SAH/SAF. See [data formats and conversion](data-formats.md). The client loads external fonts from `data/fonts/`. Official client packages include the pinned external pack with its coverage manifest and licenses.

## Portable packages

Portable client and server packages are built by the maintainers and attached to
the [GX releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest); the
packaging scripts are not part of the source repository. To run from source,
build with the scripts above and place the converted `data/` directory beside the
client as described earlier. Keep game archives out of Git.

## External typography and UTF-8

The bundled regular face is unmodified Wine Tahoma in `data/fonts/ui.ttf`, with 217 lazy
Noto Unicode/colour-emoji fallback faces indexed by `fonts.json`. The complete
redistributable pack is pinned by [`tools/font_pack.lock.json`](https://github.com/Spelunkern/Shaiya-GX/blob/c09edbcca1898f3d5865b7feaf56eeca0e16bee4/tools/font_pack.lock.json) and included in both
native client release archives. Preserve its LGPL/OFL license notices and per-font
copyrights. No game fonts are embedded and no OS font installation is required.
The primary UI font is the bundled Tahoma (`data/fonts/ui.ttf`); a local `arial.ttf`
is no longer preferred. `SHAIYA_FONT` and `SHAIYA_FONT_BOLD` override the font paths. [`tools/prepare_fonts.py`](https://github.com/Spelunkern/Shaiya-GX/blob/c09edbcca1898f3d5865b7feaf56eeca0e16bee4/tools/prepare_fonts.py) is an optional
maintainer import step requiring fontTools, not a runtime/build dependency.

The gx-v0.1.4 client/server changes use UTF-8, retaining legacy ANSI decoding
for older resources. Update both GX endpoints together. Original packet sizes
remain fixed: character creation names have 18 bytes, UI account names 18 bytes,
the legacy short-password field 16 bytes and chat payloads at most 127 bytes.
The coordinated GX authentication extension supports passwords up to 128 UTF-8
bytes; account administration and both endpoints must be updated together.
These are byte budgets,
not character counts. Truncation and backspace preserve whole grapheme clusters.
SQLite stores the resulting text without an encoding migration.

The current Drive bundle includes gx-v0.1.39 client/server binaries and complete
client data. For later binary-only updates, update both endpoints from the
matching GitHub release. Tagged releases use the reviewed
notes in `docs/releases/<tag>.md`. Local work does not trigger publication automatically.

## Application icon

For a local installation, extract an optional icon from your own EP5
`Game.exe`. Put the generated PNG sizes in `data/interface/icon/app/` for the Windows and
X11 window. Wayland uses the icon configured in the `shaiya-gx` desktop entry.
The Windows executable takes its icon from a resource generated by the same
tool; release packaging refuses a Windows client without it. The extracted
artwork and the resource stay out of the repository.

```sh
go run ./cmd/gameicon -exe /path/to/Game.exe -data /path/to/Client/data/interface/icon/app
go run ./cmd/gameicon -ico /path/to/Client/data/interface/icon/app/Game.ico -syso cmd/shaiya/rsrc_windows_amd64.syso
```
