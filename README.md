# Shaiya GX

Shaiya GX is a high-performance, open-source suite of client, server, and
development tools inspired by Shaiya 5.4. It provides a foundation for
building MMORPGs. The client and server run natively on Windows and Linux.
GX Server also officially supports FreeBSD amd64 when built from source;
the graphical client is not supported on FreeBSD.
Releases also include universal macOS builds (Apple silicon and Intel, macOS 13
or later) of the client, with OpenGL 3.3, and of GX Server; see the
[macOS notes](docs/wiki/building-and-testing.md#macos).

GX is written in Go for its readable syntax and straightforward development
workflow. The client renders with Vulkan 1.3, with an OpenGL 3.3
compatibility mode for graphics cards without it. The server uses SQLite as its embedded
database.

See the [build guide](docs/wiki/building-and-testing.md) to get started. GX Studio is the
companion editor for game data and maps.

![Character selection in Shaiya GX](screenshot.png)

[Watch Shaiya GX gameplay](https://www.youtube.com/watch?v=aVCgVkLTAy0)

[Download and play](#download-and-play) ·
[Explore GX Studio](https://github.com/Spelunkern/GX-Studio)

## Download and play

The [gx-v1.0.0 complete portable build](https://drive.google.com/file/d/1TJguaPpvOqXM01xy_KELsXvCadcinjs-/view?usp=sharing)
bundles the Windows, Linux and macOS clients, GX Server, game data, a development
database for local play, and tools including GX Studio. Everything is ready
to use after extraction. You can get started without building from source
or setting up a separate database. The latest GitHub packages include the current client binaries and the
distributable GX Server, development database and server maps.

1. Extract the entire package to a writable folder. Keep `Client/` and
   `Server/` intact.
2. Open the GX Server console in a terminal. Run `Server/build/gx_console`
   on Linux or `Server/build/gx_console.exe` on Windows. At the console
   prompt, enter `start server`.
3. Launch **Shaiya GX** from the `Client/` folder. When you're done, enter
   `shutdown server` in the server console to stop it cleanly.

GX changes frequently, so we recommend keeping your build up to date.
[GitHub Releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest)
provides binary updates for an existing installation. Follow the
[portable setup and upgrade guide](docs/wiki/client-portable.md) to apply
updates while preserving your game data and server database.

[First-run guide](docs/wiki/quickstart.md)

## Community

GX is in active, advanced development with a small group of testers and
contributors. Testing, bug reports, documentation, and code contributions
are welcome. [Join the development Discord](https://discord.gg/RnMrMPdBbY) ·
[Read the contributor guide](CONTRIBUTING.md)
Everyone using or joining the project is expected to follow the
[code of conduct](CODE_OF_CONDUCT.md).

GX is developed for recreation and research. You are responsible for how you
choose to use it.

## Documentation

- [Build and test GX](docs/wiki/building-and-testing.md)
- [Run and maintain GX Server](docs/wiki/server-operations.md)
- [Explore the project wiki](https://github.com/Spelunkern/Shaiya-GX/wiki)
- [Look up game packets and wire formats](https://github.com/Spelunkern/Shaiya-GX/wiki/Game-Packets)

## License

Shaiya GX is distributed under the [BSD 3-Clause License](LICENSE). See the
[third-party licenses and notices](THIRD_PARTY_LICENSES.md) for bundled dependencies.
Keep the copyright and license notices when redistributing GX. Do not use
the author's or contributors' names to brand, endorse, or promote projects
built with this code.


