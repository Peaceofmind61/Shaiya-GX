# Contributing to Shaiya GX

Please read the [code of conduct](CODE_OF_CONDUCT.md) first.

GX includes both the client and **GX Server** (`server/`, formerly Rapture). Contribute to this repository; do not open changes against a standalone Rapture repository. Public documentation, commit messages and review discussions should be in English.

## Project direction

The goal is a functional foundation that faithfully reproduces original Shaiya behavior. Contributions should advance that shared foundation. GX is not tailored to each person's private-server preferences, custom rules or personal feature requests. An original Shaiya feature is welcome; unrelated additions, unusual graphical overhauls and visual redesigns outside the original game's direction are out of scope.

The technical direction is **Go**, the **native Vulkan 1.3** client renderer, and **Linux as the primary development platform**. Windows remains a supported build and runtime target; preserve its compatibility while developing primarily on Linux.

## Ways to contribute

Contributions do not have to be code or complete systems. We welcome:

- Bug reports and fixes, with reproduction steps when possible.
- Refactors that improve clarity or maintainability while preserving behavior.
- Complete implementations of missing original features.
- Corrections to existing features that behave differently from original Shaiya.
- Reverse engineering, documented findings, format/protocol analysis and reproducible evidence.
- Optimizations backed by measurements that preserve original behavior and appearance.
- Suggestions and discussions aligned with this project's direction.

For parity work, explain the original behavior, GX's current behavior and the evidence for the proposed correction. Incomplete findings can still be useful when their limits and open questions are clear. You can contribute through an issue or discussion without submitting a pull request.

## Set up

1. Read [README](README.md), [build instructions](docs/wiki/building-and-testing.md), [architecture](docs/wiki/architecture.md) and the component's status/parity notes.
2. Install Go 1.27.5, an x64 C compiler and the documented platform dependencies.
3. Develop primarily on Linux and build with `tools/build.sh`. Use `tools/build.ps1` for the supported Windows target.
4. Run `go vet ./...`.
5. Use compatible loose client `data/` locally; see [data formats](docs/wiki/data-formats.md) for importing archives. Server maps and the requested test DB are included; client game data is not.

## Scope and design

Keep modules small, readable and focused. The server is authoritative for combat, inventory and persistence. Client prediction is presentation/movement only. Preserve packet bytes and original asset interpretation; document deliberate visual adaptations and known differences. Gameplay corrections must be grounded in original behavior and supported by evidence. Personal rule changes and unrelated visual redesigns do not belong in the shared foundation.

SQLite is the primary production database, with embedded operation for straightforward deployment. Keep storage inside `server/internal/db` and avoid spreading SQL/backend-specific assumptions through gameplay or UI code.

## Evidence

Tests are not part of this repository and contributions do not need them. Verify gameplay changes against the original behavior and, for UI/rendering changes, provide comparable captures describing the scene, resolution and data version. Never probe a personal or production runtime.

Report what was actually tested. Call out Wine versus native Windows, GPU/driver limitations and remaining parity gaps. Full visual and gameplay parity requires tests with local game data.

## Data and publication policy

The project screenshot in `screenshot.png` is approved for the README. Ask before adding other images.

Allowed fixtures are `server/data/` (supplied server maps/configuration and the intentionally shared development DB/manifest) and the authored GX Server icon. The shared DB intentionally includes test accounts, characters and inventory; do not refresh it from a different runtime without explicit authorization. Update the SQLite snapshot and its manifest together.

Never commit `data.sah`, `data.saf`, original executables, client textures/models/music, private fonts, personal runtime DBs, local overrides, credentials, packets, private/unapproved screenshots, research dumps, build outputs or private backups. Keep game-asset rights separate from the source license. Preserve [third-party licenses and notices](THIRD_PARTY_LICENSES.md) and [server/LICENSE](server/LICENSE).

Publish portable server binaries as GX release assets. Do not commit generated archives or executables into source history.

## Submit a change

Open an issue for substantial behavior/design changes, then submit a focused pull request. Explain the concrete before/after behavior, why it is needed, the affected client/server component and validation. Link an issue if applicable. Keep unrelated reformatting out of the diff. Document user-visible configuration or workflow changes in the guides. Include no account passwords or private screenshots in issue reports.
