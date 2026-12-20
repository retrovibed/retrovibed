import 'dart:async';

import 'package:retrovibed/design.kit/file.drop.well.dart';
import 'package:material_ui/material_ui.dart';
import 'package:http/http.dart' as http;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/media.dart' as media;
import 'package:retrovibed/meta.dart' as meta;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/lucene.dart' as lucene;
import 'package:retrovibed/torrentx/display.dart' as torrentx;
import 'downloading.scope.dart';
import 'download.display.dart';
import 'grid.settings.dart';
import 'magnet.links.dart';

class AvailableList extends StatefulWidget {
  final EdgeInsets padding;
  final TextEditingController? controller;
  final StreamController<media.Download> events;
  final List<Widget> leading;
  final List<Widget> trailing;
  const AvailableList(
    this.events, {
    super.key,
    this.controller,
    this.leading = const [],
    this.trailing = const [],
    this.padding = EdgeInsets.zero,
  });

  @override
  State<StatefulWidget> createState() => _AvailableListDisplay();
}

class _AvailableListDisplay extends State<AvailableList> with ds.Stateful, ds.LoadingState {
  StreamSubscription<void>? subscription;
  String _focused = '';
  Widget _tuning = ds.Empty;
  media.DownloadSearchResponse _res = media.discoveredsearch.response(
    next: media.discoveredsearch.request(limit: 32),
  );

  Future<void> refresh(media.DownloadSearchRequest req) {
    return httpx
        .withRetry(() => context.apimedia.discovered.available(req, options: [context.authz.meta.request]))
        .then((v) {
          setState(() {
            _res = v;
            loading = false;
          });
        })
        .catchError((e) {
          setState(() {
            cause = ds.errors.http.auto(e, onTap: () => refresh(_res.next));
            loading = false;
          });
        }, test: httpx.ErrorsTest.httpauto)
        .catchError((e) {
          setState(() {
            cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  // replaced with the scope's notifier in initState, see dispose for why it is held.
  ValueNotifier<media.Download> _downloading = ValueNotifier<media.Download>(media.download.empty());

  void _syncupdate() {
    ds.fnOnChange(_res.items, _downloading.value, (d) => d.media.id == _downloading.value.media.id);
  }

  @override
  void initState() {
    super.initState();
    subscription = widget.events.stream.listen((v) {
      // an empty download signals a full refresh instead of an in place update.
      if (media.download.isEmpty(v)) {
        refresh(_res.next);
        return;
      }

      setState(() {
        _res = media.DownloadSearchResponse(
          items: ds.fnOnChange(_res.items, v, (d) => d.media.id == v.media.id),
          next: _res.next,
        );
      });
    });

    _downloading = context.downloading.current;
    _downloading.addListener(_syncupdate);
    ds.postframe(() => refresh(_res.next));
  }

  @override
  void dispose() {
    // looking the scope up through the context is unsafe once the element is deactivated.
    _downloading.removeListener(_syncupdate);
    subscription?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    // resolved here, modals and async callbacks below may sit outside of the scope.
    final api = context.apimedia.discovered;
    final upload =
        (
          FilesEvent v, {
          StreamSink<httpx.UploadProgress>? progress,
        }) {
          setState(() {
            loading = true;
          });

          final tracked = context.uploading.progress;

          return Future.microtask(() {
            return Future.wait(
                  v.files.map((c) {
                    final abort = Completer<void>();
                    return media.media
                        .uploadable(c.path, c.name, c.mimeType!, progress: tracked, abort: abort)
                        .then((v) {
                          return api.upload(
                            (method, url) =>
                                http.AbortableMultipartRequest(method, url, abortTrigger: abort.future)..files.add(v),
                          );
                        })
                        .then((uploaded) {
                          return api.download(uploaded.media.id);
                        })
                        .catchError((_) => media.DownloadBeginResponse(), test: httpx.ErrorsTest.aborted);
                  }),
                )
                .then((v) => ds.NullWidget)
                .catchError((cause) {
                  return ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
                })
                .whenComplete(() => widget.events.add(media.Download()));
          });
        };

    return ds.Table(
      loading: loading,
      cause: cause,
      children: _res.items,
      padding: widget.padding,
      leading: Column(
        verticalDirection: defaults.isCompact ? VerticalDirection.up : VerticalDirection.down,
        children: [
          ds.SearchTray(
            autoscroll: true,
            autofocus: defaults.desktop,
            input: ds.SearchTray.kInput.copyWith(hintText: "search downloadable content"),
            controller: widget.controller,
            filters: [
              lucene.Boolean.auto('completed', false, (v) {
                setState(() => _res.next.completed = v);
                refresh(_res.next);
              }),
              lucene.Boolean.auto('hidden', false, (v) {
                setState(() => _res.next.hidden = v);
                refresh(_res.next);
              }),
              lucene.Mimetype.auto('mimetype', (v) {
                setState(() {
                  _res.next.mimetypes.clear();
                  if (v.isNotEmpty) _res.next.mimetypes.add(v);
                });
                refresh(_res.next);
              }),
            ],
            onSubmitted: (v) {
              setState(() {
                _res.next.query = v;
                _res.next.offset = ds.Table.offset(0);
              });
              return refresh(_res.next);
            },
            next: (i) {
              setState(() {
                _res.next.offset = i;
              });
              refresh(_res.next);
            },
            current: _res.next.offset,
            empty: ds.Table.offset(_res.items.length) < _res.next.limit,
            leading: [
              ...widget.leading,
              ds.FileDropWell.icon(
                upload,
                mimetypes: [mimex.bittorrent],
                tooltip: "upload",
                help: ds.Hint(Text("upload torrent files to download")),
              ),
              ds.buttons.Link(
                onPressed: () {
                  ds.modals.push(
                    context,
                    MagnetDownloads(
                      onSubmitted: (magents) {
                        final pending = magents.map(
                          (v) => api.magnet(
                            media.MagnetCreateRequest(uri: v),
                            options: [context.authz.meta.request],
                          ),
                        );
                        return Future.wait(pending, eagerError: true).then((_) {
                          widget.events.add(media.Download());
                          ds.modals.of(context)?.reset();
                        });
                      },
                    ),
                  );
                },
                help: ds.Hint(Text("upload magnet urls to download")),
              ),
            ],
            tuning: ds.buttons.Settings(
              onPressed: () => setState(() {
                _tuning = _tuning == ds.Empty
                    ? GridSettings(
                        _res.next,
                        onChange: (media.DownloadSearchRequest n) {
                          setState(() {
                            _res.next = n;
                          });
                        },
                      )
                    : ds.Empty;
              }),
              help: ds.Hint(Text("display advance settings")),
            ),
            help: ds.Hint(const Text("search discovered content, use @ to access advanced filtering")),
          ),
          meta.TransfersRow(),
        ],
      ),
      ds.Table.expanded<media.Download>(
        leading: [...widget.trailing, _tuning],
        (v) {
          return ds.KeyPressAware.delete(
            onPress: () {
              return media.discovered
                  .reset(v.media.id, options: [context.authz.meta.request])
                  .then((_) {
                    widget.events.add(v);
                  })
                  .catchError((cause) {
                    ScaffoldMessenger.of(context).showSnackBar(
                      SnackBar(content: Text("failed to reset: ${cause}")),
                    );
                  });
            },
            media.RowDisplay(
              media: v.media,
              leading: [Icon(mimex.icon(v.media.mimetype))],
              help: ds.Hint.multiline([
                Text("A downloadable media item."),
                ds.HelpLabelled(
                  label: Text("tap"),
                  description: Text("expand details: file path, size, and distribution status"),
                ),
                ds.HelpLabelled(
                  label: Text("delete"),
                  description: Text("remove the item"),
                ),
              ]),
              highlighted: _focused == v.media.id,
              onTap: () async {
                setState(() {
                  _focused = _focused == v.media.id ? '' : v.media.id;
                });
              },
              trailing: [
                ds.LoadingIconButton(
                  icon: media.download.icon(v),
                  disabled: media.download.downloading(v) && !media.download.paused(v),
                  help: ds.Hint(
                    Text(
                      media.download.typography(v),
                    ),
                  ),
                  onPressed: () => media.discovered
                      .download(
                        v.media.id,
                        options: [context.authz.meta.request],
                      )
                      .then((d) {
                        widget.events.add(d.download);
                      })
                      .catchError((cause) {
                        ScaffoldMessenger.of(context).showSnackBar(
                          SnackBar(
                            content: Text("Failed to download: $cause"),
                          ),
                        );
                        return null;
                      }),
                ),
              ],
              expanded: _focused != v.media.id
                  ? ds.Empty
                  : Column(
                      spacing: defaults.spacing / 2,
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        DownloadDisplay(
                          v,
                          onVerify: (download) => ds.modals.asyncfn(
                            context,
                            (completion) => ds.Confirmation.yesNo(
                              content: Text(
                                "Are you sure you want to verify ${v.media.description}?",
                              ),
                              onConfirm: (context) {
                                media.discovered
                                    .update(
                                      v.media.torrentId,
                                      download..verifyAt = DateTime.now().toUtc().toIso8601String(),
                                      options: [context.authz.meta.request],
                                    )
                                    .then((_) => completion.complete())
                                    .catchError((cause) {
                                      completion.completeError(cause);
                                    });
                              },
                              onCancel: (_) => completion.complete(),
                            ),
                          ),
                          onReset: () => ds.modals.asyncfn(
                            context,
                            (completion) => ds.Confirmation.yesNo(
                              content: Text(
                                "Are you sure you want to reset ${v.media.description}?",
                              ),
                              onConfirm: (context) {
                                httpx
                                    .withRetry(
                                      () => api.reset(
                                        v.media.id,
                                        options: [
                                          context.authz.meta.request,
                                        ],
                                      ),
                                    )
                                    .then((u) {
                                      setState(() {
                                        _res = media.DownloadSearchResponse(
                                          items: ds.fnOnChange(
                                            _res.items,
                                            u.download,
                                            (d) => d.media.id == v.media.id,
                                          ),
                                          next: _res.next,
                                        );
                                      });
                                      completion.complete();
                                    })
                                    .catchError((cause) {
                                      completion.completeError(cause);
                                    });
                              },
                              onCancel: (_) => completion.complete(),
                            ),
                          ),
                          onDelete: () => ds.modals.asyncfn(
                            context,
                            ds.Confirmation.dangerous(
                              content: Text(
                                "Are you sure you want to permanently delete ${v.media.description}?",
                              ),
                              onConfirm: (ctx) => httpx
                                  .withRetry(
                                    () => api.delete(
                                      v.media.id,
                                      options: [ctx.authz.meta.request],
                                    ),
                                  )
                                  .then((_) {
                                    setState(() {
                                      _res = media.DownloadSearchResponse(
                                        items: ds.fnOnChange(_res.items, null, (d) => d.media.id == v.media.id),
                                        next: _res.next,
                                      );
                                    });
                                  }),
                            ),
                          ),
                        ),
                        torrentx.TorrentDisplay.fromID(
                          v.media.torrentId,
                        ),
                      ],
                    ),
            ),
          );
        },
      ),
    );
  }
}
