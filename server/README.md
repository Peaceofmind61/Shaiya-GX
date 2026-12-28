# GX Server

The integrated server component of [Shaiya GX](../README.md), formerly Rapture. This directory is part of the parent GX repository and Go module; it is not a separate project or submodule.

**GX Server** is terminal-only. Run `build/gx_console[.exe]` and enter `start` / `stop`. Closing the console leaves login/world running.

From the GX root:

```sh
./server/tools/build.sh
```

On Windows use `server/tools/build.ps1`. FreeBSD amd64 is officially supported for the server when built from source; see [FreeBSD operations](../docs/wiki/server-operations.md#freebsd-server-builds-and-service). Portable Linux/Windows archives, including the terminal console and login/world services, are published in [GX releases](https://github.com/Spelunkern/Shaiya-GX/releases/latest).

**SQLite is the primary production database, with embedded operation for straightforward deployment and distribution.** The distributed seed retains the author's current test accounts, characters, items and definitions. First startup copies it into an independent mutable runtime; updates preserve existing runtime state.

Read [first run](../docs/wiki/quickstart.md), [build instructions](../docs/wiki/building-and-testing.md), [operations](../docs/wiki/server-operations.md), [storage](../docs/wiki/server-storage.md), distribution and parity notes. Keep existing `RAPTURE_*` environment variables and `rapture.sqlite` filenames for compatibility. Source copyright/license is preserved in [LICENSE](LICENSE).

GM role and the six server-authorized commands are documented in [GM controls](../docs/wiki/gm-commands.md).

Mobs move over the original `data/maps/` walk masks; World holds no map
geometry. See locomotion authority.

The [common GX Wiki server reference](https://github.com/Spelunkern/Shaiya-GX/wiki/Server-Architecture)
documents the complete server structure, every package, SQLite transactions,
security/operations and the opcode/codec catalog. Editable sources live in the
parent repository under docs/wiki/ and publish to that same common Wiki.
