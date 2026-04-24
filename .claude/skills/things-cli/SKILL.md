---
name: things-cli
description: Use when working with Things 3 (Cultured Code) via the `things` CLI tool in this repo — creating or updating to-dos, projects, and headings; listing inbox/today/upcoming/areas/projects/tags/headings; searching tasks; or invoking the Things URL scheme (`things:///`). Covers every flag (including heading-id, list-id, area-id, reveal, show-quick-entry, creation/completion-date, x-callback-url), the `add-json` bulk command for full project trees with headings, the extended `search` (--in, --notes, --tag, --status, --exact, --case-sensitive, regex via "re:"), the extended `show` (--query, --filter), and behaviour rules like auth-token requirements, URL encoding (%20 not +), and JSON output shape.
---

# things CLI skill

The `things` binary in this repo is a Go CLI for Things 3 (macOS). Reads go
through AppleScript (`osascript`); writes go through the Things URL scheme
(`things:///`) via macOS `open`. All output is JSON on stdout; errors are
JSON on stderr with a non-zero exit code.

## Architecture at a glance

| Layer | Where | Notes |
|---|---|---|
| CLI (Cobra) | `internal/cli/` | one file per command |
| Reader | `internal/reader/` | `scripts.go` builds AppleScript, `reader.go` executes |
| Writer | `internal/writer/` | `url.go` builds URLs, `writer.go` opens them |
| Model | `internal/model/` | `Todo`, `Project`, `Area`, `Tag`, `Heading`, `Ref` |
| Config | `internal/config/` | `~/.things-go.yaml`, stores `auth-token` |

Writes are **fire-and-forget**: the CLI cannot confirm that Things accepted
the data. Reads launch Things 3 automatically if it isn't running.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | command error (bad flags, missing args) |
| 2 | Things 3 error (not running, AppleScript failed) |
| 3 | config error (missing `auth-token`) |

## Read commands

### `things list <target> [flags]`

Valid targets: `inbox`, `today`, `upcoming`, `anytime`, `someday`,
`completed`, `canceled`, `trash`, `logbook`, `areas`, `projects`, `tags`,
`headings`.

| Flag | Notes |
|---|---|
| `--tag <name>` | filter by tag |
| `--project <uuid>` | filter todos by project, **required** for `headings` |
| `--area <uuid>` | filter todos by area |
| `--heading <uuid>` | filter todos to those under a specific heading |
| `--recursive` | include nested items (projects get their `todos` + `headings`; areas get their `todos`) |

Examples:
```sh
things list today
things list projects --recursive
things list headings --project PROJ-UUID
things list today --heading HEAD-UUID     # to-dos under a heading
```

### `things get <id>`

Tries to-do → project → heading in order. Returns the match as a JSON object
with entity-specific fields preserved (projects keep `todos`/`headings` when
present, headings keep `archived`). Tags are flattened from the AppleScript
`tagNames` CSV to a `tags` array.

### `things search <query> [flags]`

Without any flags, returns **an array of to-dos** (legacy shape, name-only
substring match).

With any flag or a `re:` prefix, returns
`{"todos":[...], "projects":[...], "headings":[...]}` containing only the
requested entity types.

| Flag | Notes |
|---|---|
| `--in <types>` | comma list of `todos,projects,headings` (default `todos`) |
| `--notes` | also match the notes field (todos + projects) |
| `--tag`, `--project`, `--area`, `--list`, `--status` | todo filters |
| `--status` | `open`, `completed`, `canceled` |
| `--exact` | full-string equality, not substring |
| `--case-sensitive` | AppleScript is case-insensitive by default |
| query starts with `re:` | regex (compiled in Go, applied after AppleScript pre-filter) |

Examples:
```sh
things search milk                                   # legacy, todos array
things search "Phase" --in todos,projects,headings   # object output
things search "quarterly" --notes --status open
things search "re:^Meet" --in todos
things search "Buy milk" --exact --case-sensitive
```

## Write commands

### `things add [flags]`

Required: `--title`.

| Flag | Notes |
|---|---|
| `--notes`, `--when`, `--deadline`, `--tags`, `--checklist` | basic fields |
| `--list <name>` vs `--list-id <uuid>` | project/area target; ID wins |
| `--heading <name>` vs `--heading-id <uuid>` | heading target; ID wins and resolves project on its own |
| `--completed`, `--canceled` | initial status |
| `--show-quick-entry` | open Things Quick Entry pre-filled instead of saving directly (add only) |
| `--creation-date`, `--completion-date` | ISO8601 overrides (imports with preserved history) |
| `--reveal` | navigate to the new item in Things |
| `--x-success`, `--x-error`, `--x-source` | x-callback-url integration |

Scheduling (`--when`): `today`, `tomorrow`, `evening`, `anytime`, `someday`,
`YYYY-MM-DD`, or `YYYY-MM-DD@HH:mm` (adds a reminder).

**Heading gotcha:** the `heading` NAME param is ignored by Things unless a
project is specified AND the named heading actually exists in that project.
Prefer `--heading-id` for scripting — it resolves the project itself and
fails loudly in the UI if the heading doesn't exist.

### `things add-project [flags]`

Required: `--title`. Supports everything `add` does except
heading/list/list-id/show-quick-entry. Adds `--area`, `--area-id`, and
`--todos` (comma-separated initial to-do titles).

### `things update <id> [flags]` (requires auth-token)

Superset of `add` plus:

| Flag | Notes |
|---|---|
| `--add-tags` | append to existing tags instead of replacing |
| `--append-notes`, `--prepend-notes` | patch the notes field |
| `--append-checklist`, `--prepend-checklist` | patch checklist items |
| `--clear <field>` | blank a field; repeatable. Valid: `when`, `deadline`, `tags`, `notes`, `list`, `heading`, `checklist` |

### `things update-project <id> [flags]` (requires auth-token)

Same as `update` minus heading/checklist; `--clear` accepts
`when|deadline|tags|notes|area`.

### `things add-json [flags]` (auth-token required when payload contains any `"operation":"update"`)

Bulk create/update with full project trees (including headings).

| Flag | Notes |
|---|---|
| `--file <path>` | read payload from file; use `-` for stdin |
| `--json <string>` | inline payload |
| `--reveal`, `--x-success`, `--x-error`, `--x-source` | as on `add` |

Payload is a JSON array following Cultured Code's ThingsJSONCoder schema:
top-level items are to-dos or projects; projects' `items` accept to-dos or
headings; headings' `items` accept only to-dos. See
[reference.md](reference.md) for a full payload example.

### `things show [id|list] [flags]`

Open Things to a specific item, built-in list, query, or filtered view.

| Flag | Notes |
|---|---|
| positional `<id\|list>` | same as `--id` (back-compat); e.g. `inbox`, `today`, UUID |
| `--query <name>` | first match by name (like Things' quick find) |
| `--filter <tags>` | comma-separated tag names |

`id` takes precedence over `query` when both are given.

## Config

```sh
things config show                          # JSON of current config
things config set auth-token <TOKEN>        # required for update*, add-json-with-updates
```

Token source: Things → Settings → General → Things URLs.

## JSON shape notes

- `Todo` now has a `heading` field (`null` or `{id, name}`); added alongside
  the existing `project` and `area` refs.
- `Project` gets `todos` and `headings` arrays only under `--recursive`.
- `Heading` has `id`, `name`, `archived`, `creationDate`,
  `modificationDate`, `project`.
- All date fields are ISO8601 strings or `null`.

## Common recipes

**Find a heading, then add a todo under it:**
```sh
HID=$(things list headings --project PROJ-UUID | jq -r '.[] | select(.name=="Planning") | .id')
things add --title "Kickoff" --heading-id "$HID" --reveal
```

**Clear a todo's deadline and tags at once:**
```sh
things update TODO-UUID --clear deadline --clear tags
```

**Search incomplete work tasks with "review" in the notes:**
```sh
things search review --in todos --notes --tag work --status open
```

**Bulk create a project from JSON:** see [reference.md](reference.md).

## When editing this codebase

- New URL-scheme params: add a field to the relevant `*Opts` in
  `internal/writer/url.go`, wire via `addParam` / `addBoolParam`
  (never reinvent — they handle blanks correctly), and expose a flag in the
  matching `internal/cli/*.go`.
- Spaces in URLs must encode as `%20`, not `+`. `encodeQuery` in
  `writer/url.go` already enforces this — keep using it.
- New AppleScript: always run user input through `escapeAppleScript`
  (`reader/scripts.go`). Reuse `todoLoopScript` or `headingJSONHelper`
  rather than hand-building JSON strings.
- `_private_experimental_ json` does NOT include the heading relationship —
  that's why `todoJSONHelper` splices it in. Don't go around this.
- Tests: `make test` (unit) and `make test-integration` (requires Things 3
  running). Unit tests mock `Executor` / `Opener`; keep that pattern.
