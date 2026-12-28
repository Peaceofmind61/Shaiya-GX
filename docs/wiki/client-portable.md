# Shaiya GX portable client and server

## [Download the complete portable — Client + Server + Data](https://drive.google.com/file/d/1TJguaPpvOqXM01xy_KELsXvCadcinjs-/view?usp=sharing)

**gx-v1.0.0 for Windows, Linux and macOS.** This
Google Drive package includes the clients, GX Server, GX Studio, client game
data, fonts and the development database.
**Everything is included; no separate data download is needed.**
Extract the entire package into a writable folder:

```text
Shaiya GX Portable/
  Client/
    Shaiya GX                        Linux
    Shaiya GX.exe                    Windows
    Shaiya GX.app                    macOS
    data/                            shared by every client
  Server/
    build/                           Linux and Windows; macos/ for macOS
    data/
    Start GX Server.sh / .bat / .command
  GX Studio/
    Linux/
    Windows/
    macOS/
  Start GX Studio.sh / .bat
```

Start the server with `Server/Start GX Server.bat` on Windows or
`Server/Start GX Server.sh` on Linux or `Server/Start GX Server.command` on macOS,
then enter `start` in the console. Open the client for your system in `Client/`.
Keep `Client/data/` beside the clients.

On macOS, first remove the quarantine mark as described in the
[macOS notes](building-and-testing.md#macos). Open `GX Studio/macOS/GX Studio.app`
for Studio.

**Latest binary update: [GitHub Releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest).**
The Drive portable includes [GX Studio](https://github.com/Spelunkern/GX-Studio/releases) in `GX Studio/`.

Client packages now include `data/Vehicle/bones.ini` alongside fonts; merge both.
Starting with gx-v0.1.25, GX Server packages omit the former movement and
dungeon geometry catalogs. Player collision and floor detection run in the
client. Server packages still include the distributable SVMAP files, the
development seed and the offline mount-definition migration tool.

The [GitHub combined binary portable](https://github.com/Spelunkern/Shaiya-GX/releases/latest/download/gx-portable-all-platforms.zip)
has the same `Client/` and `Server/` layout, with fonts, server maps and the development seed.
The client renders with Vulkan 1.3 and falls back to an OpenGL 3.3 compatibility
mode, with the GX Effects, when Vulkan cannot start. `RENDERER=AUTO`, `VULKAN` or
`OPENGL` under `[GX]` in `CONFIG.INI`, the Graphics API option or `-renderer`
chooses it. On a new installation the compatibility mode starts with Anti Aliasing
and Water Surface off. The active API appears below the metrics.
The executable includes its shaders. Linux also needs ALSA and X11/Wayland runtime libraries. The published Linux build targets Ubuntu 24.04 (glibc 2.39); a local build may have different requirements. If extraction loses execute permissions, run `chmod +x 'Shaiya GX'`.

The executable discovers adjacent data independently of the working directory. For development, `-data PATH` or `SHAIYA_DATA` overrides it. Compatible data uses PNG interface images and cursors, Ogg Vorbis audio, and an EP5 `Character/Skill.SData`. Legacy SAH/SAF archives do not load directly.

Source, build instructions and third-party font sources: https://github.com/Spelunkern/Shaiya-GX

## Updating existing client data

Update GX Server and the client together and preserve the existing server runtime database.
See the [gx-v0.1.24 upgrade guide](https://github.com/Spelunkern/Shaiya-GX/releases).

To update an older installation with the GitHub binaries, close the client and
run the following commands from a source checkout. Set `ORIGINAL_CLIENT` to the
original archive directory and `SHAIYA_DATA` to your active loose-data directory.

```sh
go run ./cmd/assets -data "$ORIGINAL_CLIENT" png cl.tga "$SHAIYA_DATA/interface/cl.png"
```

The light uses `interface/cl.png`.

## Startup diagnostics

Missing or damaged interface images use placeholders instead of aborting startup.
See `logs/client.log` beside the executable (and `client.previous.log` for the
preceding session). The log starts with the system specifications and records
failures. Use `-verbose` for detailed graphics and resource diagnostics.
Read-only installations fall back to the user cache or
temporary directory. Blocking errors display the diagnostic location; see
[troubleshooting](troubleshooting.md).
