# Decisions

Format facts come only from the verbatim official documents in `docs/spec/`. Derived notes in
`C:\Users\IP\.agents\skills\id3v2\references\` are hints; the verbatim sections decide disputes.
The v2.4 changes document explicitly says it does not claim to be complete or correct, so it is
authority only for documented differences. — `docs/spec/id3v2.4.0-changes.txt`, "Status of this document".

## Owner decisions (2026-11-29)

| Topic | Decision | Reason / citation |
|---|---|---|
| `copyright` | Validate strictly: `TCOP` must start with four digits and a space (`YYYY `). Reject other values; do not auto-prefix a year. | v2.3 §4.2.1 (TCOP), v2.4 Native Frames §4.2.4 (TCOP). The spec gives no remediation rule. |
| URL input | Support structured `urls[]` with explicit `kind`; `url` is a convenience alias for `kind: "artist"` (`WOAR`). Both in one call is an error. | There is no generic URL frame. `WOAR` is the official artist/performer page. v2.3 §4.3, §4.3.1; v2.4 Native Frames §4.3, §4.3.1. The scalar alias is a tool convention, not a spec name. |
| Field coverage | Implement all safe text/URL/localized fields; keep binary/special frames unsupported. | `C:\Users\IP\.agents\skills\id3v2\references\frames.md` §"Unsupported-by-default areas". |
| v2.4-only fields on v2.3 | Reject the write with an actionable error. Do not silently downgrade or drop. | v2.4 Changes §5 lists frames new in v2.4; v2.3 §4.2.1 has no targets for `TDEN`, `TDRL`, `TDTG`, `TMOO`, `TPRO`, `TSOA`, `TSOP`, `TSOT`, `TSST`, `TMCL`, `TIPL`. |
| Version conversion | Do not change version implicitly. When forced, report representable losses in `losses[]`. | v2.4 Changes §4–§5; `conversion-and-editing.md` §"Documented frame replacements", §"First principle". |
| Tests | Table-driven tests for the field→frame mapping and validation, plus small round-trip regression tests. | Owner decision for minimal tests; the extra regressions cover v2.3 `IPLS`, UTF-16 terminator alignment, date precedence and URL-alias clearing. |

## Tool conventions (not ID3 spec rules)

- Empty string clears a scalar; empty `[]` clears a list; a missing JSON property means "leave unchanged".
  The spec only requires a non-empty frame body. — v2.3 §"ID3v2 frame overview"; v2.4 Main Structure §4.
- Clearing the `url` alias removes only `WOAR`, not other URL kinds. `url`/`urls` and
  `year`/`recording_date` are mutually exclusive in one call; an explicit `recording_date` wins over a
  stored `year`, an explicit `year` writes only the year frame, and a version change rewrites dates from
  the most precise stored value.
- Scalar `comment` maps to one `COMM` frame with empty descriptor and language chosen from the text
  (`rus` for Cyrillic, otherwise `eng`). The spec is silent on a default language for a scalar comment.
  Use structured `comments[]` for explicit `(language, description)` values.
- Language codes are normalized to lower case; `XXX` is used for unknown. v2.4 Main Structure §4 says
  lower case and `XXX`; v2.3 §"ID3v2 frame overview" only says ISO-639-2.
- ISO-8859-1 representability is checked for URL bytes and plain W-frame payloads. — v2.3
  §"ID3v2 frame overview"; v2.4 Main Structure §4.
- `involved_people` and `musician_credits` are arrays of alternating strings. v2.3 `IPLS` stores
  terminated pairs (v2.3 §4.4); v2.4 `TIPL`/`TMCL` are text frames whose general form allows
  null-separated string lists (v2.4 Native Frames §4.2, §4.2.2).
- A v2.4 precise timestamp written to v2.3 `recording_date` is split into `TYER` (`YYYY`), `TDAT`
  (`DDMM`) and `TIME` (`HHMM`); seconds and month-only precision are reported in `losses[]`, never
  silently invented. — v2.3 §4.2.1; v2.4 Native Frames §4.2.5; v2.4 Changes §4;
  `conversion-and-editing.md` §"Dates".
- `languages` accepts at most one code on v2.3; v2.3 §4.2.1 gives no separator for a list, and
  v2.4 Native Frames §4.2.3 uses the null-separated list.

## Unsupported by default

Binary/special frames require payloads that a generic text-tag tool must not guess: `APIC` (cover
only via `id3_set_cover`), `SYLT`, `POPM`, `PCNT`, `UFID`, `PRIV`, `GEOB`, `MCDI`, `COMR`, `OWNE`,
`AENC`, `ENCR`, `GRID`, `LINK`, `RBUF`, `ETCO`, `MLLT`, `POSS`, `EQUA`/`EQU2`, `RVAD`/`RVA2`,
`RVRB`, `SYTC`, `SEEK`, `SIGN`, `ASPI`, `CHAP`/`CTOC`, `ATXT`, `TSIZ`.
— v2.3 §"Declared ID3v2 frames"; v2.4 Native Frames §4; `docs/spec/id3v2-chapters-1.0.txt`;
`docs/spec/id3v2-accessibility-1.0.txt`; `frames.md` §"Unsupported-by-default areas".
Unknown frames are preserved as-is; encrypted, compressed, grouped or read-only frames are not
rewritten by this tool. — v2.3 §"Frame header flags"; v2.4 Main Structure §4.1, §4.1.1, §4.1.2.
