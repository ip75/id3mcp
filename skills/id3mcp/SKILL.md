---
name: id3mcp
description: Use when an agent needs to read or edit MP3 ID3 tags and covers through the local id3mcp MCP server, including listing MP3s, previewing changes, editing text/URL/localized fields, setting or extracting front covers, or configuring the id3mcp MCP server in a client.
---

# id3mcp

Use the `id3mcp` MCP server for local MP3 tag operations inside a configured `ID3MCP_ROOT`. The server is Go, stdio-based, and mutates files only through its MCP tools.

For format semantics — what a frame means, which encoding or uniqueness rule applies, what a v2.3 → v2.4 conversion may legally change — load the `id3v2` skill. This skill covers tool use and safety; it is not a format authority.

## Boundary

Read and write MP3 tags and covers only through `id3mcp` MCP tools. Use the shell only for inspection, such as listing directories or checking that a file exists. For edits, use `id3_set`, `id3_set_cover`, and `id3_extract_cover`; do not substitute external taggers, ffmpeg, mutagen, or custom scripts.

## Setup

- Install: `go install github.com/ip75/id3mcp@latest` (Go 1.27+) or build from source with `go build -o id3mcp .` (use `id3mcp.exe` on Windows).
- Require `ID3MCP_ROOT` pointing at a working directory containing a copy of the current MP3 batch. Do not point it at a large archive.
- FreeBSD/macOS/Linux client config:

```bash
mcp add id3mcp --command "$HOME/go/bin/id3mcp" --env ID3MCP_ROOT "$HOME/music/work"
```

- Generic JSON config:

```json
{
  "mcpServers": {
    "id3mcp": {
      "command": "/path/to/id3mcp",
      "args": [],
      "env": { "ID3MCP_ROOT": "/path/to/music/work" }
    }
  }
}
```

- Windows Crush config:

```powershell
mcp add id3mcp --command "C:/path/to/id3mcp.exe" --env ID3MCP_ROOT "C:/music/work"
```

## Workflow

1. Start with `id3_list` or `id3_read`. Use `id3_list` with `recursive=true` only when subdirectories are needed; it returns up to 200 files and `truncated=true` when capped.
2. Before any mutation, call `id3_set` or `id3_set_cover` with `confirm=false` and show the diff/preview to the owner.
3. Call the same mutating tool with `confirm=true` only after the owner approves the preview.
4. Verify the result with `id3_read`. Never claim a write succeeded without a confirmed tool result.
5. Respect limits: batch size `ID3MCP_MAX_FILES` (default 25), MP3 size `ID3MCP_MAX_BYTES`, image size `ID3MCP_MAX_IMAGE`. Split large jobs into batches.

## Tools

| Tool | Use | Mutates |
|---|---|---|
| `id3_list` | List `.mp3` files in a directory inside root. `recursive=true` includes subdirectories. | No |
| `id3_read` | Read tags and cover summary; no image bytes. | No |
| `id3_set` | Edit text, URL and localized tags. `confirm=false` previews; `confirm=true` writes. Empty string clears a scalar, empty `[]` clears a list. `track`/`disc`: `"3"` or `"3/12"`. | Yes |
| `id3_set_cover` | Set front cover from `.jpg`/`.jpeg`/`.png` inside root. `confirm=false` previews. | Yes |
| `id3_extract_cover` | Extract cover to a file inside root. | Yes (image file) |

## Fields

Legacy scalars: `title`, `artist`, `album`, `album_artist`, `genre`, `year`, `track`, `disc`, `composer`, `comment`.
Additional scalars: `content_group`, `subtitle`, `original_album`, `set_subtitle`, `original_artist`, `lyricist`,
`original_lyricist`, `conductor`, `remixer`, `encoded_by`, `length`, `playlist_delay`, `bpm`, `initial_key`,
`isrc`, `file_type`, `media_type`, `mood`, `sort_album`, `sort_performer`, `sort_title`, `copyright`,
`produced_notice`, `publisher`, `file_owner`, `radio_station`, `radio_owner`, `original_filename`,
`encoder_settings`, `original_year`, `release_date`, `recording_date`, `encoding_date`, `tagging_date`.
Structured: `languages`, `involved_people`, `musician_credits`, `urls`, `user_text`, `comments`, `lyrics`,
`terms_of_use`.

- `copyright` and `produced_notice` must start with `YYYY `; reject values like `Студия БВГМ(с)` rather than inventing a year.
- `url` is an alias for `urls` with `kind: "artist"` (`WOAR`). For other URL frames use `urls` with explicit `kind`; `description` only for `kind: "custom"`. Never send both `url` and `urls`. Clearing `url` removes only the artist URL.
- `comment` and `comments` are mutually exclusive; so are `year` and `recording_date`.
- v2.4-only fields require `force_version=4`; the tool reports losses in `losses[]` instead of downgrading silently.
- Empty string clears a scalar; empty `[]` clears a list; a missing property means no change.
- Binary frames are not editable through `id3_set`; use `id3_set_cover` for covers.

Frame IDs, encodings and conversion rules come from the `id3v2` skill and the server repository `docs/DECISIONS.md`; this skill is not a format authority.

## Behavior and safety

- Paths must resolve inside `ID3MCP_ROOT`; symlink escapes and unexpected file types are rejected.
- New/default tags write ID3v2.3 with UTF-16. Existing v2.4 stays UTF-8. Use `force_version=4` only when explicitly needed.
- ID3v1 is stripped on write by default; `ID3MCP_STRIP_V1=0` keeps it.
- Mutating writes create `<file>.mp3.id3mcp.bak` before the first write and do not overwrite that backup on later writes.
- Do not guess missing fields, do not write covers as text, and do not claim a write succeeded without a confirmed tool result.

## Source

Canonical skill: `skills/id3mcp/SKILL.md` in the `id3mcp` repository. This copy is kept in sync with it.
