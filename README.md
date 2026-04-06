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

**List targets:** `inbox`, `today`, `upcoming`, `anytime`, `someday`, `completed`, `canceled`, `trash`, `logbook`, `areas`, `projects`, `tags`

**Flags:**

| Flag | Description |
|------|-------------|
| `--tag <name>` | Filter by tag name |
| `--project <uuid>` | Filter by project UUID |
| `--area <uuid>` | Filter by area UUID |
| `--recursive` | Include nested items (to-dos within projects/areas) |

### Write

| Command | Description |
|---------|-------------|
| `things add [flags]` | Create a to-do |
| `things add-project [flags]` | Create a project |
| `things update <id> [flags]` | Update a to-do |
| `things update-project <id> [flags]` | Update a project |
| `things show <id\|list>` | Open Things app to item or list |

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
| `--heading` | Heading within a project |
| `--completed` | Mark as completed |
| `--canceled` | Mark as canceled |

**`add-project` flags:** Same as `add` plus `--area` and `--todos` (comma-separated titles).

**`update` flags:** Same as `add` plus `--append-notes`, `--prepend-notes`, `--add-tags`, `--append-checklist`, `--prepend-checklist`.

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
