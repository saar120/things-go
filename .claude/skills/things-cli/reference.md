# things-cli reference

Extended examples and payload schemas that aren't essential reading but are
invaluable when you need them.

## `add-json` payload schema

The payload is a JSON **array** of containers. Each element follows the
[ThingsJSONCoder](https://github.com/culturedcode/ThingsJSONCoder) shape:

```json
{
  "type": "<to-do|project|heading|checklist-item>",
  "operation": "create | update",
  "id": "<uuid, required when operation=update>",
  "attributes": {
    "title": "...",
    "items": [ /* nested objects */ ]
  }
}
```

Rules:
- Only `to-do` and `project` may appear at the top level.
- A `project`'s `items` may contain `to-do` or `heading`.
- A `heading`'s `items` may contain only `to-do`.
- A `to-do`'s `items` may contain only `checklist-item`.
- `operation` defaults to `create`.
- If **any** item in the payload uses `"operation": "update"`, an
  auth-token is required. The CLI detects this automatically and surfaces
  exit code 3 if the token is missing.

### Full example — create a project with headings, to-dos, and checklist items

```json
[
  {
    "type": "project",
    "attributes": {
      "title": "Trip to Rome",
      "notes": "May long weekend",
      "when": "2026-05-22",
      "deadline": "2026-05-26",
      "tags": ["travel", "personal"],
      "items": [
        {
          "type": "heading",
          "attributes": { "title": "Before we leave" }
        },
        {
          "type": "to-do",
          "attributes": {
            "title": "Book flights",
            "checklistItems": [
              { "type": "checklist-item", "attributes": { "title": "Outbound" } },
              { "type": "checklist-item", "attributes": { "title": "Return" } }
            ]
          }
        },
        {
          "type": "to-do",
          "attributes": { "title": "Reserve hotel" }
        },
        {
          "type": "heading",
          "attributes": { "title": "On arrival" }
        },
        {
          "type": "to-do",
          "attributes": { "title": "Pick up keys from Airbnb" }
        }
      ]
    }
  }
]
```

Invoke with:
```sh
things add-json --file rome.json --reveal
```

### Update example — rename a to-do and move it under a heading

```json
[
  {
    "type": "to-do",
    "operation": "update",
    "id": "A2F3-UUID",
    "attributes": {
      "title": "Book refundable flights",
      "headingID": "H9B2-UUID"
    }
  }
]
```

This needs `auth-token`. Either:
```sh
things config set auth-token <TOKEN>
```
once per machine, or Things will silently ignore the update.

## AppleScript internals

The reader builds AppleScript that queries Things 3 and emits JSON using the
app's `_private_experimental_ json` property — with one exception. That
property does **not** include the heading relationship on a to-do. To fix
that, `todoLoopScript` and `GetScript` call a small AppleScript handler
(`todoJSONHelper`) that splices `"heading": {"id":..., "name":...}` into the
JSON before returning it.

If you ever need to extend what's returned on a to-do, do it in that
handler — don't parse-and-rebuild the JSON on the Go side.

Headings have no `_private_experimental_ json`, so the reader builds their
JSON by hand in `headingJSONHelper`.

## URL scheme quirks

- **Spaces must be `%20`**, not `+`. Go's `url.Values.Encode()` outputs `+`
  by default; `encodeQuery` in `writer/url.go` replaces it. Always route
  through that helper.
- **Empty parameter = clear**: sending `?when=` (key with equals but no
  value) tells Things to blank that field. That's how `--clear when`
  works — it appends `&when=` to the already-encoded URL.
- **`heading-id` beats `heading`**; `list-id` beats `list`; `area-id`
  beats `area`. If both are passed, the ID wins and the name is ignored.
- **`heading` by name is silently ignored** unless a project is also
  specified and a heading with that exact name exists in it.

## Common pitfalls

- Running `things update ...` with no `auth-token` exits 3; the error
  message tells you the command to set it.
- `search` without any flags returns an array of to-dos (legacy shape).
  Any flag — or a `re:` prefix on the query — switches to an object with
  `todos`/`projects`/`headings` keys. Scripts that consumed the array
  must keep calling without flags.
- Integration tests (`make test-integration`) require Things 3 to be
  running on macOS. Unit tests don't.
- Writes are fire-and-forget. If you need to confirm a change landed,
  follow the write with a `things get <id>` read.
