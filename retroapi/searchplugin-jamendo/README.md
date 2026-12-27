# searchplugin-jamendo

Search plugin for [Jamendo](https://www.jamendo.com)'s catalogue of Creative Commons music. Results point directly at Jamendo's download urls, not a torrent. Only audio searches produce results; any other mimetype returns nothing.

## Client id

Jamendo's API is free for non-commercial use but needs a personal client id. Create one at <https://devportal.jamendo.com/>. Keep it private: the API terms forbid sharing it, so it is never built into the published module. Every user supplies their own.

Until a client id is configured the plugin does nothing (it writes a hint to stderr and returns no results), so it is safe to auto-install before you have one.

## Install

The plugin is a wasm module that the daemon loads from its `search.d` directory (`~/.config/retrovibed/search.d` on Linux). The daemon watches that directory, so a new or replaced plugin is picked up without a restart.

### From the community

The release workload publishes `jamendo.wasm` into the `media` community. A device running `retrovibed community sync media --autodownload` installs it automatically. Then set your client id, see below.

### With the CLI

From the repository root:

```
retrovibed ddisc search plugin install ./retroapi --package ./searchplugin-jamendo --name jamendo -e RETROVIBED_JAMENDO_CLIENT_ID=your-client-id
```

If you're running from source rather than an installed binary:

```
go -C shallows run ./cmd/retrovibe/... ddisc search plugin install ../retroapi --package ./searchplugin-jamendo --name jamendo -e RETROVIBED_JAMENDO_CLIENT_ID=your-client-id
```

Do not use `-b main.…` to bake the client id into the binary if you intend to share it.

### Changing settings later

```
retrovibed ddisc search plugin config jamendo -e RETROVIBED_JAMENDO_CLIENT_ID=your-client-id
```

or edit them from the plugin settings in the console. A blank value is treated as unset.

### Removing

Delete `jamendo.wasm` and `jamendo.env` from `search.d`, or disable it from the console to keep the files.

### Checking it works

Run the plugin directly, outside the daemon, to see its raw output (one JSON result per line):

```
RETROVIBED_JAMENDO_CLIENT_ID=your-client-id go run ./searchplugin-jamendo search --mimetype audio --query "ambient" --rows 3   # run from retroapi/
```

## Configuration

| Variable | Purpose |
| --- | --- |
| `RETROVIBED_JAMENDO_CLIENT_ID` | your personal Jamendo API client id (required, sensitive) |
| `JAMENDO_SOURCE` | provenance tag on results (default `jamendo.com`) |

## Behavior

- Tracks whose artist has disabled downloads are skipped.
- `recommendations` emits what is currently popular on Jamendo (`popularity_week`).
- `--genre <uuid>` (repeatable, the music genres in `ddiscapi.GenresMusic`) restricts a search through jamendo's `fuzzytags`; uuids without a jamendo tag (e.g. tv/movie genres) are ignored, and a search with only such genres returns nothing.
- `--adult` and `--public` are accepted but have no effect; Jamendo has no adult filter and every result is public.
