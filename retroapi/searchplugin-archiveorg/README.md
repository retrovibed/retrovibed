# searchplugin-archiveorg

Search plugin for the [Internet Archive](https://archive.org). Queries `advancedsearch.php` (no API key) and emits one result per item, pointing at the item's `<id>_archive.torrent`. That torrent embeds archive.org's web seeds, so downloads work even with no peers.

## Install

The plugin is a wasm module that the daemon loads from its `search.d` directory (`~/.config/retrovibed/search.d` on Linux). The daemon watches that directory, so a new or replaced plugin is picked up without a restart.

### With the CLI (recommended)

`ddisc search plugin install` compiles a Go module to wasm and copies it into `search.d`. Point it at the `retroapi` module and select this package. From the repository root:

```
retrovibed ddisc search plugin install ./retroapi --package ./searchplugin-archiveorg --name archiveorg
```

If you're running from source rather than an installed binary:

```
go -C shallows run ./cmd/retrovibe/... ddisc search plugin install ../retroapi --package ./searchplugin-archiveorg --name archiveorg
```

Settings can be passed at install time with `-e KEY=VALUE`, for example `-e ARCHIVEORG_COLLECTION=opensource_audio`. Use `-b main.source=my-mirror` to bake a different default provenance tag into the binary.

### By hand

Build the wasm yourself and copy it into `search.d`. Copy it to a temporary name and rename it, so the daemon never sees a half-written file:

```
GOOS=wasip1 GOARCH=wasm go build -o archiveorg.wasm ./searchplugin-archiveorg   # run from retroapi/
cp archiveorg.wasm ~/.config/retrovibed/search.d/archiveorg.wasm.tmp
mv ~/.config/retrovibed/search.d/archiveorg.wasm.tmp ~/.config/retrovibed/search.d/archiveorg.wasm
```

For a daemon on another machine, copy the file into that machine's `search.d` the same way (for example with `scp`, then `mv` over ssh).

### Changing settings later

```
retrovibed ddisc search plugin config archiveorg -e ARCHIVEORG_COLLECTION=moviesandfilms
```

or edit them from the plugin settings in the console. A blank value is treated as unset.

### Removing

Delete `archiveorg.wasm` and `archiveorg.env` from `search.d`. To keep the files but stop the plugin from running, disable it from the console instead.

### Checking it works

Run the plugin directly, outside the daemon, to see its raw output (one JSON result per line):

```
go run ./searchplugin-archiveorg search --mimetype video --query "night of the living dead" --rows 3   # run from retroapi/
```

No API key or account is needed, only outbound HTTPS to `archive.org`.

## Configuration

| Variable | Purpose |
| --- | --- |
| `ARCHIVEORG_SOURCE` | provenance tag on results (default `archive.org`) |
| `ARCHIVEORG_COLLECTION` | restrict to one collection, e.g. `moviesandfilms`, `opensource_audio` |

## Behavior

- Discovery mimetypes map to archive.org `mediatype` filters (video/movies/tv to `movies`, audio/music to `audio`, text to `texts`, image to `image`). Mimetypes with no equivalent search everything.
- `Health` is the item's download count (clamped), `Bytes` is `item_size`.
- `Licensed` is set only when the item's `licenseurl` is Creative Commons or public domain, otherwise unknown.
- `--adult` and `--public` are accepted but have no effect.
- `recommendations` emits nothing yet.
