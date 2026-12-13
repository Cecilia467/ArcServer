<div align="center">

<img src="assets/icon.png" width="128" height="128" alt="ArcServer Logo" />

# ArcServer

![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go)
![MCPE Version](https://img.shields.io/badge/MCPE-0.14.3-green?style=flat)
![Protocol](https://img.shields.io/badge/Protocol-70-lightgrey?style=flat)
![License](https://img.shields.io/badge/License-AGPL--3.0-blue?style=flat)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux-blue?style=flat)

**An unofficial, community-maintained fork of [SCAXE-GO](https://github.com/ScaxeTeam/SCAXE-GO-CE)** —
a high-performance MCPE 0.14.3 server core written from scratch in Go.

*This fork adds real whitelist enforcement, password-based login, config-driven difficulty and inbound MCPE batch-packet support.*

</div>

---

## About This Project

ArcServer is a **fork** of [SCAXE-GO](https://github.com/ScaxeTeam/SCAXE-GO-CE) by SCAXE Team. It keeps the
upstream world-generation engine, protocol layer and plugin system, and layers a small set of
server-management fixes on top — mainly the things you need to actually *operate* a public
MCPE 0.14 server: a whitelist that works, passwords so player names cannot be impersonated,
and a difficulty setting that is not hardcoded.

| Item | Value |
| --- | --- |
| Upstream repository | [ScaxeTeam/SCAXE-GO-CE](https://github.com/ScaxeTeam/SCAXE-GO-CE) |
| Fork base commit | `cf9bb7a4c9432ca8be87e1a680de208e0c9ebcf3` |
| Program version | Scaxe Go v0.3.9 "rain+" (MCPE 0.14.3, Protocol 70) |
| License | [GNU Affero General Public License v3.0](LICENSE) |

> **Unofficial fork.** ArcServer is not maintained, tested, audited, endorsed or distributed by
> SCAXE Team. See [Unofficial Redistributions Notice](docs/UNOFFICIAL_REDISTRIBUTIONS.md).

### AGPL-3.0 compliance

SCAXE-GO is licensed under the GNU AGPL-3.0, so this fork is too:

- The upstream [`LICENSE`](LICENSE) file is kept unchanged.
- The **complete corresponding source code** of this fork is published in this repository —
  no binary-only distribution.
- Every local modification relative to upstream is documented in
  [`docs/FORK_CHANGES.zh-CN.md`](docs/FORK_CHANGES.zh-CN.md) (and summarized below).
- If you run a modified version of this software as a network service, AGPL-3.0 §13 requires
  that you offer the corresponding source of *your* version to the users of that service.

---

## What This Fork Changes

Short summary — see [docs/FORK_CHANGES.zh-CN.md](docs/FORK_CHANGES.zh-CN.md) for details.

| Area | Upstream behaviour | In ArcServer |
| --- | --- | --- |
| Whitelist | `/whitelist` only printed a message; `white-list` was never checked on login | Real `whitelist.json` persistence, login gate, kick of unauthorised online players, `/whitelist add/remove/list/on/off/reload` |
| Player identity | Anyone could join with any username (offline mode) | Optional password login (`auth-enabled=true`), PBKDF2-HMAC-SHA256 salted hashes, 5-attempt lockout, 120 s verification timeout, `/resetpassword` |
| Difficulty | Hardcoded to `1` (easy) in login packets and player objects | Read from `server.properties`; `/difficulty` persists changes and syncs online players |
| Inbound packets | Bare packets only; client `0x92` BatchPackets were dropped | Batch packets are decompressed and dispatched, so chat, movement and login work normally |
| Config | Loaded once at startup | Config path is retained so runtime commands can save changes back to `server.properties` |

The fork also carries unit tests for the new password store/login flow and for inbound
batch-packet decoding (`go test ./pkg/auth/... ./pkg/server/...`).

---

## Features

- **High-Precision World Generation** — Based on Overworld core algorithm logic, 93.77% terrain consistency
- **Bit-Level GenLayer Precision** — Biome system achieves 99.9% bit-level accuracy
- **1:1 Block Property Parity** — 182 registered blocks with properties matching the reference core exactly
- **High-Performance Concurrency** — Thread-safe chunk generation powered by Go goroutines
- **Full Protocol Implementation** — Complete MCPE 0.14.3 (Protocol 70) support
- **Lua Plugin System** — Extensible plugin architecture with Lua scripting and hot-reload
- **EULA Acceptance** — AGPL-3.0 license agreement on first startup

---

## Implemented Features

### Core Systems

#### Block System

Complete block property system with automated parity verification:

| Metric               | Result         |
| -------------------- | -------------- |
| Registered Blocks    | 182 / 256      |
| Properties per Block | 14             |
| Parity Test Result   | 182/182 (100%) |

**14 verified properties per block:**
Name, Hardness, BlastResistance, LightLevel, LightFilter, Solid, Transparent, Replaceable, ToolType, FlammableChance, BurnChance, DiffusesSkyLight, FuelTime, Flowable

#### World Generation Engine (Gorigional)

World generation engine based on Overworld core algorithm logic:

| Module               | Status   | Accuracy          |
| -------------------- | -------- | ----------------- |
| Density Grid Terrain | Complete | 93.77%            |
| GenLayer Biomes      | Complete | 99.9% bit-level   |
| Villages             | Complete | 100%              |
| Desert Temple        | Complete | 100%              |
| Jungle Temple        | Complete | 100%              |
| Witch Hut            | Complete | 100%              |
| Abandoned Mineshaft  | Complete | 100%              |
| Stronghold           | Complete | 100%              |
| Caves                | Complete | SinTable-aligned  |
| Ravines              | Complete | SinTable-aligned  |
| 128-Height Squash    | Complete | MCPE 0.14 adapted |

#### Biome System

Complete biome and decorator system:

**Major Biomes:**
- Plains / Sunflower Plains
- Forest / Flower Forest
- Taiga / Cold Taiga
- Jungle / Jungle Edge
- Desert / Beach
- Savanna / Plateau
- Mesa / Mesa Plateau
- Roofed Forest
- Extreme Hills
- Swamp

**Decoration Generation:**
- Trees: Oak, Birch, Spruce, Pine, Acacia, Dark Oak, Mega Jungle, Mega Pine
- Ores: Coal, Iron, Gold, Redstone, Diamond, Lapis Lazuli (precise RNG sequences)
- Vegetation: Flowers, Grass, Mushrooms, Cacti, Sugar Cane, Lily Pads
- Terrain Features: Lakes, Dungeons, Ice Spikes

#### Network Protocol Layer

Full implementation of MCPE 0.14.3 (Protocol 70):

| Packet Category   | Count | Status   |
| ----------------- | ----- | -------- |
| Login/Auth        | 6     | Complete |
| Chunk Data        | 4     | Complete |
| Entity Management | 12    | Complete |
| Player Actions    | 10    | Complete |
| Items/Inventory   | 8     | Complete |
| World Events      | 8     | Complete |
| Other             | 15+   | Complete |

**Protocol Features:**
- BatchPacket (0x92) compression
- StartGame (0x95) full initialization
- RakNet reliable transport layer
- NBT little-endian serialization

#### Command System

45+ admin and player commands implemented:

| Category          | Commands                                                                             |
| ----------------- | ------------------------------------------------------------------------------------ |
| **Player Mgmt**   | `/ban`, `/ban-ip`, `/kick`, `/op`, `/deop`, `/whitelist`, `/pardon`, `/resetpassword` |
| **Game Mode**     | `/gamemode`, `/defaultgamemode`, `/difficulty`                                        |
| **Teleport/Loc**  | `/tp`, `/spawnpoint`, `/setworldspawn`                                               |
| **Items/Effects** | `/give`, `/enchant`, `/effect`, `/xp`                                                |
| **World Edit**    | `/setblock`, `/fill`, `/world_edit`                                                  |
| **Server Mgmt**   | `/stop`, `/save`, `/time`, `/weather`, `/seed`                                        |
| **Information**   | `/help`, `/list`, `/status`, `/version`, `/tps`, `/ping`                             |
| **Communication** | `/say`, `/tell`, `/me`                                                               |
| **Other**         | `/kill`, `/summon`, `/particle`, `/biome_find`, `/mw`                                |

#### Lua Plugin System

Built-in Lua scripting engine for server extensibility:

- YAML-based plugin descriptors (`plugin.yml`)
- Event listener API (`events.listen`)
- Command registration API (`commands.register`)
- Player, Server, Level, Logger, and Scheduler APIs
- Plugin management commands (`/plugins`, `/luaplugin`)

**Example plugin structure:**
```
plugins/
  example/
    plugin.yml      # Plugin metadata
    main.lua        # Plugin entry point
```

#### Entity System

- Entity base class (Entity)
- Living entities (Living/Mob)
- Human entities (Human)
- Item drop entities (ItemEntity)
- AABB collision detection
- Entity attributes system (Attributes)
- Entity metadata (Metadata)
- AI behavior framework

#### EULA System

- First-run AGPL-3.0 license display and acceptance prompt
- Acceptance state persisted to `eula.txt`
- Server refuses to start without license acceptance

---

## Technical Verification

### World Generation Accuracy

Verified against seed `114514` across 1280 chunks (approximately 33.8 million blocks):

| Metric            | Result | Notes                          |
| ----------------- | ------ | ------------------------------ |
| **Block ID Diff** | 7.03%  | Primarily floating-point drift |
| **Biome Diff**    | 0.12%  | Near bit-level precision       |
| **Structure Pos** | 100%   | Exact match                    |

### Block Property Parity

Automated parity test results:

| Metric              | Result    |
| ------------------- | --------- |
| **Blocks Tested**   | 182 / 182 |
| **Properties Each** | 14        |
| **Failures**        | 0         |

### Key Issues Resolved

- Ore RNG consumption (NextDouble to NextFloat)
- Surface depth coordinate scaling (16x multiplication fix)
- Chunk seeding alignment (magic constants)
- Ravine math functions (65536-entry SinTable)
- Population seeding fix (dynamic multipliers)
- BFS light propagation engine
- Biome color alpha channel

---

## Quick Start

### Requirements

- Windows / Linux
- Go 1.22 or newer (only needed to build)

### Build

```bash
# Windows (cmd)
go build -trimpath -o scaxe-server.exe ./cmd/server

# Linux / macOS
go build -trimpath -o scaxe-server ./cmd/server
```

You can also use `Compile-Windows.cmd` / `Compile-Linux.sh`, or the provided
`Start-Server.cmd` on Windows once the binary exists.

### Run

```bash
./scaxe-server            # uses ./server.properties (created with defaults if missing)
./scaxe-server --config path/to/server.properties --debug --no-color
```

Stop the server gracefully with the console command `stop` or `Ctrl+C` (worlds are saved).

### Command-Line Options

```
--version           Show version information and exit
--help              Show help message and exit
--config PATH       Path to server.properties (default: server.properties)
--debug             Enable debug logging (shows packet details)
--no-color          Disable colored output
```

### Configuration

`server.properties` is generated automatically on first start. The canonical set of keys is
shown in [`server.properties.example`](server.properties.example). Key settings:

```properties
server-name=ArcServer
server-port=19132
server-ip=0.0.0.0
max-players=20
motd=A MCPE 0.14.3 server
gamemode=0
difficulty=1
level-name=world
level-seed=
level-type=gorigional
online-mode=false
white-list=false
auth-enabled=true
view-distance=8
pvp=true
```

Notes:

- The file is re-written in canonical form at every startup; unknown keys are not preserved.
- `online-mode` must stay `false` — Xbox Live authentication is not implemented.
- `difficulty` is honoured by login packets and player behaviour in this fork (upstream hardcoded `1`).
- `white-list` and `auth-enabled` are enforced by this fork; see the sections below.

---

## Whitelist

When `white-list=true`:

- Players are checked against `whitelist.json` at login; unwanted players are rejected.
- Players already online are kicked when they are not on the list.
- The list is matched by username (case-insensitive); the legacy `cid` field is kept but unused.
- An **empty** whitelist means *nobody* can join — add players before enabling it.

Administration (console or OP):

```
whitelist add <player>      # add and persist to whitelist.json
whitelist remove <player>   # remove
whitelist list              # show entries
whitelist on|off            # toggle and persist to server.properties
whitelist reload            # re-read whitelist.json from disk
```

## Password Login

MCPE 0.14 clients have no Xbox authentication, so without `online-mode` anyone can join using
someone else's name. This fork adds an optional password layer (`auth-enabled=true`, default on):

- **First join of a name:** movement and interactions are frozen and the player is asked (in chat)
  to choose a 6–32 character password, then to confirm it. On success the salted hash is stored in
  `accounts.json` and the player is unfrozen.
- **Returning player:** the player must type the password before moving or interacting. Five wrong
  attempts disconnect the player; 120 seconds without verification kicks them.
- **Storage:** `accounts.json`, PBKDF2-HMAC-SHA256 (16-byte random salt, 120000 iterations,
  32-byte key). Plaintext passwords are never stored.
- **Forgot password:** an admin can run `resetpassword <player>` to delete the account entry; the
  player will be asked to register again on next join. With the server stopped you can also edit
  `accounts.json` directly (keys are lowercase player names).

Set `auth-enabled=false` to return to upstream's password-less behaviour.

> This was implemented in the core rather than as a Lua plugin: the upstream plugin event bus
> (`events.listen`) is not wired to the core events, and Lua state cannot be shared safely across
> the threaded event paths — and login gating is security-sensitive.

---

## Known Limitations (inherited from upstream)

1. **Pong advertises the wrong version**: `pkg/server/server.go` hardcodes `60 / 0.14.2` in the
   pong string while `internal/version` declares `70 / 0.14.3`. Clients still connect.
2. **`level-seed` is not wired to the generator**: the world seed is hardcoded (`12345` in
   `pkg/level/level.go`); the config key is read/saved but ignored.
3. **Offline mode only**: Xbox Live authentication (`online-mode=true`) is not implemented.
4. **Whitelist legacy field**: `cid` in `whitelist.json` is currently ignored.

---

## Technical Highlights

### Algorithm Architecture

Built from scratch based on Overworld core algorithm logic:

- **World Generation** — Based on Overworld core density grid and GenLayer pipeline
- **Protocol & Physics** — Compatible with MCPE 0.14 protocol specification

### 128-Height Squash Strategy

Adapted for the MCPE 0.14 128-block height limit:

| Parameter          | Vanilla (256h) | Squashed (128h)    |
| ------------------ | -------------- | ------------------ |
| Noise Segments (Y) | 33             | 17                 |
| StretchY           | 12.0           | 24.0               |
| Base Height        | base + noise   | (base + noise) / 2 |

### Concurrency Safety

- Fully stateless chunk generation
- Local buffer noise generation
- Thread-safe random number instances

---

## License

This project is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)** —
see [`LICENSE`](LICENSE). It is a fork of SCAXE-GO, © SCAXE Team and contributors, and the
upstream license and notices are retained.

---

## Unofficial Redistributions Notice

SCAXE-GO is an official SCAXE Team project. Some third-party projects may claim to be based on
older SCAXE / ScaxePHP / Genisys-related code, but they are not maintained, tested, audited,
endorsed, or distributed by SCAXE Team unless explicitly listed by them.

Users should be careful with third-party redistributions, especially when source code or binaries
are distributed only as archive files such as `src.zip`, `bin(Windows).zip`, or `bin(Linux).7z`.
Archive-based distribution is not automatically a license violation, but it reduces auditability
and makes it harder to verify source history, source/binary correspondence, and GPL/LGPL/AGPL
compliance.

For details, see [Unofficial Redistributions Notice](docs/UNOFFICIAL_REDISTRIBUTIONS.md).

<div align="center">

**ArcServer — unofficial fork of SCAXE-GO**

**Upstream: Made by SCAXE Team · Fork maintained by Cecilia467**

</div>
