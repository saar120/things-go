# things-go

A Go CLI for [Things 3](https://culturedcode.com/things/) — read and write your tasks from the terminal. Designed for LLM consumption (JSON-only output), but works great for humans too.

**Read** via AppleScript | **Write** via Things URL scheme

## Prerequisites

- **macOS** — Things 3 is macOS/iOS only, and this CLI uses AppleScript + the `open` command
- **[Things 3](https://culturedcode.com/things/)** — must be installed (read commands will launch it automatically)
- **Go 1.25+** — for building from source

## Install

```sh
git clone https://github.com/saaramrani/things-go.git
cd things-go
make install
```

This builds the binary and moves it to `/usr/local/bin/things`.

Or build without installing:

```sh
make build
./things version
```

## Quick Start

```sh
# List your tasks
things list inbox
things list today
things list upcoming

# Search
things search "buy milk"

# Get a specific task by ID
things get ABC123-UUID

# Create a task
things add --title "Buy milk" --when tomorrow

# Create with a reminder (include time)
things add --title "Meeting prep" --when "2026-04-07@09:00"

# Create a project with tasks
things add-project --title "Trip Planning" --todos "Book flights,Reserve hotel,Pack bags"
```

## Commands

### Read

| Command | Description |
|---------|-------------|
| `things list <target>` | List items from a view |
| `things get <id>` | Get a single item by ID |
| `things search <query>` | Search tasks by name |

**List targets:** `inbox`, `today`, `upcoming`, `anytime`, `someday`, `completed`, `canceled`, `trash`, `logbook`, `areas`, `projects`, `tags`, `headings`

**Flags:**

| Flag | Description |
|------|-------------|
| `--tag <name>` | Filter by tag name |
| `--project <uuid>` | Filter by project UUID (required for `headings`) |
| `--area <uuid>` | Filter by area UUID |
| `--heading <uuid>` | List to-dos under a specific heading |
| `--recursive` | Include nested items (to-dos + headings within projects/areas) |

`things get <id>` works for to-dos, projects, **and** headings — it tries each
in order and returns the one that matches.

### Search

```sh
# Simple name substring search (todos only) — unchanged
things search milk

# Search names and notes
things search "quarterly" --notes

# Search across entity types
things search "Phase" --in todos,projects,headings

# Combine with filters
things search "design" --tag work --status open --project PROJ-UUID

# Exact / case-sensitive match
things search "Buy milk" --exact --case-sensitive

# Regex — prefix the query with re:
things search "re:^Meet"
```

| Flag | Description |
|------|-------------|
| `--in <types>` | Comma-separated: `todos`, `projects`, `headings` (default: `todos`) |
| `--notes` | Also match notes (to-dos & projects) |
| `--tag <name>` | Restrict todos to tag |
| `--project <uuid>` | Restrict todos to project |
| `--area <uuid>` | Restrict todos to area |
| `--list <name>` | Restrict todos to a built-in list (`inbox`, `today`, …) |
| `--status <s>` | `open`, `completed`, or `canceled` |
| `--exact` | Full-string equality instead of substring |
| `--case-sensitive` | Case-sensitive match (AppleScript is case-insensitive by default) |

With only a query (no flags), output is an array of to-dos for backwards
compatibility. When `--in` includes `projects` or `headings`, output becomes
`{"todos":[…],"projects":[…],"headings":[…]}`.

### Write

| Command | Description |
|---------|-------------|
| `things add [flags]` | Create a to-do |
| `things add-project [flags]` | Create a project |
| `things update <id> [flags]` | Update a to-do |
| `things update-project <id> [flags]` | Update a project |
| `things add-json [flags]` | Bulk create/update from Things JSON (supports full project trees with headings) |
| `things show <id\|list> [flags]` | Open Things app to item, list, or query |

**`add` flags:**

| Flag | Description |
|------|-------------|
| `--title` | To-do title (required) |
| `--notes` | Notes |
| `--when` | When to start — see [Scheduling](#scheduling) |
| `--deadline` | Deadline (`YYYY-MM-DD`) |
| `--tags` | Comma-separated tags |
| `--checklist` | Comma-separated checklist items |
| `--list` | Project or area name |
| `--list-id` | Project or area UUID (takes precedence over `--list`) |
| `--heading` | Heading name within a project |
| `--heading-id` | Heading UUID (takes precedence over `--heading`) |
| `--completed` | Mark as completed |
| `--canceled` | Mark as canceled |
| `--show-quick-entry` | Open Things Quick Entry pre-filled instead of saving directly |
| `--creation-date` | ISO8601 override (advanced: imports with preserved history) |
| `--completion-date` | ISO8601 override |
| `--reveal` | Navigate to the new item in Things |
| `--x-success` / `--x-error` / `--x-source` | x-callback-url integration |

**`add-project` flags:** Same as `add` plus `--area`, `--area-id`, and
`--todos` (comma-separated titles). Omits `--list`/`--list-id`/`--heading`/`--show-quick-entry`.

**`update` flags:** Same as `add` plus `--append-notes`, `--prepend-notes`,
`--add-tags`, `--append-checklist`, `--prepend-checklist`, and `--clear` to
blank a field (`--clear when --clear deadline` etc.). Valid clear names:
`when`, `deadline`, `tags`, `notes`, `list`, `heading`, `checklist`.

**`update-project` flags:** Like `update` minus heading/checklist; `--clear`
accepts `when|deadline|tags|notes|area`.

**`show` flags:**

| Flag | Description |
|------|-------------|
| `--query <name>` | Show the first match by name (like Things' quick find) |
| `--filter <tags>` | Comma-separated tag names to filter the view |

**`add-json` flags:**

| Flag | Description |
|------|-------------|
| `--file <path>` | Read payload from file (`-` for stdin) |
| `--json <string>` | Inline JSON payload |
| `--reveal` | Navigate to the first created item |
| `--x-success` / `--x-error` / `--x-source` | x-callback-url integration |

The payload is a JSON array of containers following Cultured Code's
[ThingsJSONCoder](https://github.com/culturedcode/ThingsJSONCoder) schema.
When any object contains `"operation": "update"`, an auth token is required.

### Scheduling

The `--when` flag accepts:

| Value | Effect |
|-------|--------|
| `today` | Schedule for today |
| `tomorrow` | Schedule for tomorrow |
| `evening` | Schedule for this evening |
| `anytime` | Move to Anytime |
| `someday` | Move to Someday |
| `YYYY-MM-DD` | Schedule for a specific date |
| `YYYY-MM-DD@HH:mm` | Schedule with a **reminder** at that time |

### Config

Update operations require an auth token from Things 3.

```sh
# Set your auth token (find it in Things → Settings → General → Things URLs)
things config set auth-token YOUR_TOKEN

# View current config
things config show
```

## Output Format

All output is JSON. Errors go to stderr.

```sh
# Read commands return arrays or objects
things list today
# [{"id":"...","name":"Track expenses","status":"open","tags":["finance"],...}]

# Write commands return status
things add --title "Test"
# {"status":"ok"}

# Errors are structured JSON to stderr
things update SOME-ID --title "test"
# {"error":"auth-token required. Run: things config set auth-token <token>"}
```

**Exit codes:**

| Code | Meaning |
|------|---------|
| 0 | Success |
| 1 | Command error (bad flags, missing args) |
| 2 | Things 3 error (not running, AppleScript failed) |
| 3 | Config error (missing auth-token) |

## Examples

```sh
# List all tasks in a project
things list today --project "FCvLDg-PROJECT-UUID"

# List areas with their tasks
things list areas --recursive

# Create a task with tags, deadline, and reminder
things add --title "Submit report" \
  --when "2026-04-10@09:00" \
  --deadline "2026-04-10" \
  --tags "work,important" \
  --list "Work Project"

# Update a task
things config set auth-token YOUR_TOKEN
things update ABC123 --add-tags "urgent" --append-notes "Updated priority"

# Open Things to your inbox
things show inbox

# List headings inside a project
things list headings --project PROJ-UUID

# List to-dos under a specific heading
things list today --heading HEAD-UUID

# Put a new todo under a specific heading by UUID
things add --title "Draft slides" --heading-id HEAD-UUID --reveal

# Clear fields on a todo (blank the deadline and all tags)
things update TODO-UUID --clear deadline --clear tags

# Bulk-create a project with headings and todos
cat <<'JSON' > project.json
[
  {
    "type": "project",
    "attributes": {
      "title": "Trip to Rome",
      "items": [
        {"type": "heading", "attributes": {"title": "Before"}},
        {"type": "to-do", "attributes": {"title": "Book flights"}},
        {"type": "heading", "attributes": {"title": "On arrival"}},
        {"type": "to-do", "attributes": {"title": "Pick up keys"}}
      ]
    }
  }
]
JSON
things add-json --file project.json --reveal
```

## How It Works

- **Read operations** execute AppleScript via `osascript` to query Things 3's data model. Each task's `_private_experimental_ json` property provides structured JSON output.
- **Write operations** construct `things:///` URLs and execute them via macOS `open`, which hands them to Things 3. Writes are fire-and-forget — the CLI cannot confirm whether Things 3 accepted the data.

## Development

```sh
# Run unit tests
make test

# Run integration tests (requires Things 3 running)
make test-integration

# Build
make build
```

## License

MIT
