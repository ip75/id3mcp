---
name: id3mcp
description: Use when an agent needs to read or edit MP3 ID3v2 tags and covers through the local id3mcp MCP server, inside a configured ID3MCP_ROOT. Covers listing MP3s, previewing changes, editing text/URL/localized fields, setting or extracting front covers, and configuring the MCP server in a client on FreeBSD, Linux and Windows.
---

# id3mcp

Use the `id3mcp` MCP server for local MP3 tag operations inside a configured `ID3MCP_ROOT`. The server is Go, stdio-based, and mutates files only through its MCP tools. It builds for FreeBSD, Linux and Windows.

For format semantics — what a frame means, which encoding or uniqueness rule applies, what a v2.3 → v2.4 conversion may legally change — load the `id3v2` skill. This skill covers tool use and safety; it is not a format authority.

## When to use this skill

Use it when you need to:
- list MP3 files in a working directory (`id3_list`);
- read ID3 tags and cover summaries without image bytes (`id3_read`);
- edit text, URL and localized tags in a batch (`id3_set`);
- set or replace a front cover from a local image (`id3_set_cover`);
- extract an existing cover to a file (`id3_extract_cover`);
- and you want every mutation previewed before it is written (`confirm=false` → owner approval → `confirm=true`).

Do not use it for audio transcoding, archive/library management, ID3v1 editing without an explicit request, or editing outside `ID3MCP_ROOT`.

## Quick start

1. Build or install the binary for your OS (see Installation below).
2. Choose a working directory with a copy of your MP3 batch and set `ID3MCP_ROOT` to it.
3. Launch `id3mcp` — it speaks MCP over stdio; logs go to stderr.
4. Configure your MCP client to start `id3mcp` with `ID3MCP_ROOT` set (examples below).
5. Verify connectivity: ask the agent to run `id3_list` on a directory inside the root.

## Installation

### From source (any OS)

```bash
git clone https://github.com/ip75/id3mcp.git
cd id3mcp
go build -o id3mcp .
```

Go 1.27+ is required.

### Cross-build targets (Makefile)

```bash
make freebsd   # id3mcp-freebsd-amd64
make linux     # id3mcp-linux-amd64
make windows   # id3mcp-windows-amd64.exe
make all       # all three
```

Or set `GOOS`/`GOARCH` directly:

```bash
GOOS=freebsd GOARCH=amd64 go build -o id3mcp .
GOOS=linux   GOARCH=amd64 go build -o id3mcp .
GOOS=windows GOARCH=amd64 go build -o id3mcp.exe .
```

### Install with Go

```bash
go install github.com/ip75/id3mcp@latest
```

The binary lands in `$GOBIN` or `$HOME/go/bin` (Unix) / `%USERPROFILE%\go\bin` (Windows). Add it to `PATH` or use the full path in client config.

## Running the server

`id3mcp` expects an MCP client on stdin/stdout and requires `ID3MCP_ROOT`.

### FreeBSD / Linux

```bash
export ID3MCP_ROOT="$HOME/music/work"
id3mcp
# from a local build:
./id3mcp
```

### Windows (PowerShell)

```powershell
$env:ID3MCP_ROOT = "C:\music\work"
id3mcp
# or from a local build:
.\id3mcp.exe
```

## MCP client configuration

Use absolute paths — relative paths may break depending on the client working directory.

### Generic JSON (any client)

FreeBSD / Linux:

```json
{
  "mcpServers": {
    "id3mcp": {
      "command": "$HOME/go/bin/id3mcp",
      "args": [],
      "env": { "ID3MCP_ROOT": "$HOME/music/work" }
    }
  }
}
```

Windows:

```json
{
  "mcpServers": {
    "id3mcp": {
      "command": "C:\\path\\to\\id3mcp.exe",
      "args": [],
      "env": { "ID3MCP_ROOT": "C:\\music\\work" }
    }
  }
}
```

### Crush (`crushrc`)

FreeBSD / macOS / Linux:

```bash
mcp add id3mcp \
  --command "$HOME/go/bin/id3mcp" \
  --env ID3MCP_ROOT "$HOME/music/work"
```

Windows:

```bash
mcp add id3mcp \
  --command "C:/path/to/id3mcp.exe" \
  --env ID3MCP_ROOT "C:/music/work"
```

### Claude Code

Add to your MCP settings:

```json
{
  "mcpServers": {
    "id3mcp": {
      "command": "/home/user/go/bin/id3mcp",
      "args": [],
      "env": { "ID3MCP_ROOT": "/home/user/music/work" }
    }
  }
}
```

### OpenCode v2

OpenCode v2 config lives in `opencode.jsonc` (JSONC/JSON), typically at `~/.opencode/opencode.jsonc` (project) or `~/.config/opencode/opencode.jsonc` (global). Servers go under `mcp.servers.<name>`. `command` is an **array of strings**; environment variables go under `environment`, not `env`. Use `{env:NAME}` for variable substitution.

```jsonc title="opencode.jsonc"
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "servers": {
      "id3mcp": {
        "type": "local",
        "command": ["/home/user/go/bin/id3mcp"],
        "environment": {
          "ID3MCP_ROOT": "/home/user/music/work"
        }
      }
    }
  }
}
```

Windows (forward slashes or escaped backslashes):

```jsonc title="opencode.jsonc"
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "servers": {
      "id3mcp": {
        "type": "local",
        "command": ["C:/path/to/id3mcp.exe"],
        "environment": {
          "ID3MCP_ROOT": "C:/music/work"
        }
      }
    }
  }
}
```

Or via the CLI (works on any OS):

```bash
opencode mcp add id3mcp --env ID3MCP_ROOT=/home/user/music/work -- /home/user/go/bin/id3mcp
# global:
opencode mcp add --global id3mcp --env ID3MCP_ROOT=/home/user/music/work -- /home/user/go/bin/id3mcp
```

Replace paths with your actual binary location and working directory. After saving the config, OpenCode picks up the server automatically; run `opencode mcp list` to confirm it connects.

## Workflow (preview → confirm → verify)

Every mutation follows the same three-step flow:

1. **Preview.** Call `id3_set` or `id3_set_cover` with `confirm=false`. Show the returned diff/preview to the owner.
2. **Approve.** Wait for explicit owner approval.
3. **Write + verify.** Call the same tool with `confirm=true`, then verify with `id3_read`. Never claim a write succeeded without a confirmed tool result and a follow-up `id3_read`.

Respect limits: `ID3MCP_MAX_FILES` (default 25), `ID3MCP_MAX_BYTES` (100 MiB), `ID3MCP_MAX_IMAGE` (2 MiB). Split large jobs into batches.

## Tools reference

| Tool | Use | Mutates |
|---|---|---|
| `id3_list` | List `.mp3` files inside root. `recursive=true` includes subdirectories (max 200 files, `truncated=true` if capped). | No |
| `id3_read` | Read tags and cover summary (no image bytes). | No |
| `id3_set` | Edit text, URL and localized tags in a batch. `confirm=false` previews; `confirm=true` writes. | Yes |
| `id3_set_cover` | Set front cover from `.jpg/.jpeg/.png` inside root. `confirm=false` previews. | Yes |
| `id3_extract_cover` | Extract cover to a file inside root. | Yes (writes image file) |

## Fields

Legacy scalars: `title`, `artist`, `album`, `album_artist`, `genre`, `year`, `track`, `disc`, `composer`, `comment`.

Additional scalars: `content_group`, `subtitle`, `original_album`, `set_subtitle`, `original_artist`, `lyricist`, `original_lyricist`, `conductor`, `remixer`, `encoded_by`, `length`, `playlist_delay`, `bpm`, `initial_key`, `isrc`, `file_type`, `media_type`, `mood`, `sort_album`, `sort_performer`, `sort_title`, `copyright`, `produced_notice`, `publisher`, `file_owner`, `radio_station`, `radio_owner`, `original_filename`, `encoder_settings`, `original_year`, `release_date`, `recording_date`, `encoding_date`, `tagging_date`.

Structured: `languages`, `involved_people`, `musician_credits`, `urls`, `user_text`, `comments`, `lyrics`, `terms_of_use`.

Key rules:
- `copyright` / `produced_notice` must start with `YYYY `; reject values like `Студия БВГМ(с)` rather than inventing a year.
- `url` is an alias for `urls` with `kind: "artist"` (`WOAR`). For other URL frames use `urls` with explicit `kind`; `description` only for `kind: "custom"`. Never send both `url` and `urls`.
- `comment` and `comments` are mutually exclusive; so are `year` and `recording_date`.
- v2.4-only fields require `force_version=4`; losses are reported in `losses[]` instead of downgrading silently.
- Empty string clears a scalar; empty `[]` clears a list; a missing property means no change.
- Binary frames are not editable through `id3_set`; use `id3_set_cover` for covers.

Frame IDs, encodings and conversion rules come from the `id3v2` skill and `docs/DECISIONS.md`; this skill is not a format authority.

## Usage examples (what to ask the agent)

These are example requests you can make to an agent equipped with this skill, and what the agent will do:

**List files**
> "List all MP3s in /home/user/music/work, including subdirectories."
> → agent calls `id3_list` with `recursive=true`.

**Read a tag**
> "Show me the tags for track03.mp3, including covers."
> → agent calls `id3_read` for that file.

**Edit title and artist (preview first)**
> "Change the title of summer.mp3 to 'Лето' and the artist to 'Исполнитель'. Preview first, then write if it looks right."
> → agent calls `id3_set` with `confirm=false`, shows the preview, waits for approval, then calls `id3_set` with `confirm=true` and verifies with `id3_read`.

**Set a cover**
> "Set the front cover of album.mp3 from cover.jpg inside the same root."
> → agent calls `id3_set_cover` with `confirm=false`, then `confirm=true` after approval.

**Clear a field**
> "Remove the year from old.mp3."
> → agent calls `id3_set` with `year: ""` (empty string clears a scalar).

**Set a v2.4-only field on a v2.3 file**
> "Add the mood 'Energetic' to track.mp3 using ID3v2.4."
> → agent calls `id3_set` with `force_version=4`; the tool reports any representation losses in `losses[]`.

## Environment variables

| Variable | Default | Description |
|---|---|---|
| `ID3MCP_ROOT` | required | Root directory jail. All file paths must resolve inside it. |
| `ID3MCP_MAX_FILES` | `25` | Max files per call (min 1, max 100). |
| `ID3MCP_MAX_BYTES` | `104857600` (100 MiB) | Max MP3 file size. |
| `ID3MCP_MAX_IMAGE` | `2097152` (2 MiB) | Max cover image size. |
| `ID3MCP_DEFAULT_VERSION` | `3` | Default ID3v2 version for new tags (`3` or `4`). |
| `ID3MCP_STRIP_V1` | `true` | Strip ID3v1 on write. Set `0/false/no/off` to keep. |

## Safety model

- All paths are resolved and checked against `ID3MCP_ROOT`; symlink escapes are rejected.
- Only regular files with expected extensions are accepted.
- Mutating tag tools support preview (`confirm=false`).
- A backup file (`*.id3mcp.bak`) is created before the first write and not overwritten by later writes.
- Do not point `ID3MCP_ROOT` at a large archive. Work on a copied batch.

## Troubleshooting

| Problem | Likely cause | Fix |
|---|---|---|
| Client can't start the server | `ID3MCP_ROOT` not set, or binary not on `PATH` | Export `ID3MCP_ROOT` and use the absolute path to the binary in client config |
| "Path must resolve inside ID3MCP_ROOT" | File is outside the root or a symlink escapes it | Copy the file into the root and use a path inside it |
| Write rejected | v2.4-only field used without `force_version=4`, or validation failed | Add `force_version=4` or fix the value per the fields rules |
| Cover not set | Image outside root, wrong extension, or over `ID3MCP_MAX_IMAGE` | Put a `.jpg/.jpeg/.png` inside the root within the size limit |

## Source

Canonical skill: `skills/id3mcp/SKILL.md` in the `id3mcp` repository. This copy is kept in sync with it.
