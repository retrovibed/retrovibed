import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/lucene.dart' as lucene;
import 'package:retrovibed/media.dart' as _media;
import 'package:retrovibed/meta/meta.search.pb.dart' as meta;
import 'package:retrovibed/timex.dart' as timex;
import 'known.media.card.dart';
import 'known.media.typography.dart';
import './api.dart' as api;
import './api.scope.dart';

class KnownMediaDropdown extends StatefulWidget {
  final api.FnKnownSearch search;
  final TextEditingController? controller;
  final FocusNode? focus;
  final String current;
  final String mimetype;
  final String query;
  final Future<api.Known?> Function(api.Known? k) onChange;
  const KnownMediaDropdown({
    super.key,
    this.search = api.known.search,
    this.controller,
    this.focus,
    this.current = "",
    this.onChange = ds.fnAsyncPassthrough,
    this.mimetype = "",
    this.query = "",
  });

  // Applies [known] to [current] and fires the library metadatasync
  // endpoint, returning the server-updated [Media].  When [known] is null
  // and [current] has no known-media ID to clear (deactivation with nothing
  // ever selected), returns the unmodified [current].
  static Future<_media.Media> _sync(
    List<httpx.Option> authOptions,
    _media.Media current,
    api.Known? known, {
    required api.FnLibraryMetadataSync libraryMetadataSync,
  }) {
    if (known == null && uuidx.isMinMax(uuidx.fromString(current.knownMediaId))) {
      return Future.value(current);
    }
    final updated = current..knownMediaId = known?.uid ?? uuidx.min();
    return libraryMetadataSync(updated.id, updated, options: authOptions).then((v) => v.media);
  }

  static Future<void> Function() modal(
    BuildContext context,
    _media.Media current, {
    String mimetype = "",
    void Function(_media.Media) onChange = ds.fnNoop,
    api.FnKnownSearch search = api.known.search,
  }) {
    return () {
      // Capture auth and the api while the caller's context is still valid (modal opening).
      final authOptions = [context.authz.meta.request];
      final libraryMetadataSync = context.apimedia.media.metadatasync;
      return ds.modals.asyncfn<void>(
        context,
        (completion) => ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 512.0),
          child: KnownMediaDropdown(
            current: current.knownMediaId,
            query: current.description,
            mimetype: mimetype,
            search: search,
            onChange: (known) {
              return _sync(
                    authOptions,
                    current,
                    known,
                    libraryMetadataSync: libraryMetadataSync,
                  )
                  .then<void>(onChange)
                  .then(
                    // dismissing the modal completes it before the deactivate triggered sync resolves.
                    (_) => completion.isCompleted ? null : completion.complete(),
                    onError: (e) => completion.isCompleted ? null : completion.completeError(e),
                  )
                  .then((_) => known);
            },
          ),
        ),
      );
    };
  }

  @override
  State<StatefulWidget> createState() => _KnownMediaDropdown();
}

class _KnownMediaDropdown extends State<KnownMediaDropdown> with ds.Stateful, ds.LoadingState {
  api.KnownSearchResponse _res = api.known.response(
    next: api.known.request(limit: 4),
  );
  api.Known? current = null;
  bool loaded = false;

  Future<void> refresh(api.KnownSearchRequest req) {
    return widget
        .search(req..mimetype = widget.mimetype, options: [context.authz.meta.request])
        .then((v) {
          setState(() {
            _res = v;
            loading = false;
          });
          widget.focus?.requestFocus();
          ds.textediting.refocus(widget.controller);
        })
        .catchError((cause) {
          setState(() {
            loading = false;
          });
        }, test: httpx.ErrorsTest.err404)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.http.auto(cause, onTap: () => this.cause = ds.Cause.zero);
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

  Future<void> prefill() {
    if (widget.query.isEmpty) return refresh(_res.next);

    return api.known
        .match(
          api.KnownMatchRequest(query: widget.query, mimetype: widget.mimetype),
          options: [context.authz.meta.request],
        )
        .then((v) {
          if (!v.hasKnown() || _res.next.query.isNotEmpty) return refresh(_res.next);
          setState(() {
            _res.items
              ..clear()
              ..add(v.known);
            loading = false;
          });
        }, onError: (e) {
          print("DEBUG known match failed: ${e}");
          return refresh(_res.next);
        });
  }

  @override
  void initState() {
    super.initState();

    if (uuidx.isMinMax(uuidx.fromString(widget.current))) {
      ds.postframe(() {
        prefill();
      });
      return;
    }

    ds.postframe(() {
      api.known
          .cached(
            widget.current,
            () => context.apilibrary.known.get(widget.current, options: [context.authz.meta.request]),
          )
          .then(
            (w) => setState(() {
              loaded = true;
              current = w.known;
            }),
          )
          .catchError((cause) {
            setState(() {
              loading = false;
            });
          }, test: httpx.ErrorsTest.err404)
          .then((_) => prefill())
          .catchError((cause) {
            setState(() {
              this.cause = ds.errors.http.auto(cause, onTap: () => this.cause = ds.Cause.zero);
              loading = false;
            });
          }, test: httpx.ErrorsTest.httpauto)
          .catchError((e) {
            setState(() {
              cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
              loading = false;
            });
          });
    });
  }

  @override
  void deactivate() {
    if (loaded && widget.current != current?.uid) {
      widget.onChange(current);
    }
    super.deactivate();
  }

  @override
  Widget build(BuildContext context) {
    if (current != null) {
      return KnownMediaTypography(
        current!,
        trailing: [
          Spacer(),
          KnownMediaTypography.removebtn(
            context,
            widget.current,
            onPressed: () => setState(() {
              current = null;
            }),
          ),
        ],
      );
    }

    final defaults = ds.Defaults.of(context);

    return Column(
      spacing: defaults.spacing,
      children: [
        ds.Container(
          padding: defaults.padding,
          ds.SearchTray(
            input: ds.SearchTray.kInput.copyWith(hintText: "search known media"),
            controller: widget.controller,
            focus: widget.focus,
            filters: [
              lucene.DateRange.auto('released', timex.Range.everything(), (r) {
                setState(() {
                  _res.next.released = meta.DateRange(
                    oldest: timex.formatISO8601(r.begin),
                    newest: timex.formatISO8601(r.end),
                  );
                  _res.next.offset = ds.Grid.int64(0);
                });
                refresh(_res.next);
              }),
              lucene.Boolean.auto('adult', false, (v) {
                setState(() {
                  _res.next.adult = v;
                  _res.next.offset = ds.Grid.int64(0);
                });
                refresh(_res.next);
              }),
            ],
            onSubmitted: (v) {
              setState(() {
                _res.next.query = v;
                _res.next.offset = ds.Grid.int64(0);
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
            empty: ds.Grid.int64(_res.items.length) < _res.next.limit,
            autofocus: defaults.desktop,
            tuning: ds.LoadingIconButton.close(
              onPressed: () async {
                widget.onChange(current);
              },
            ),
          ),
        ),
        ds.Grid(
          padding: EdgeInsets.zero,
          children: _res.items,
          loading: loading,
          cause: cause,
          leading: [],
          (context, v) {
            return KnownMediaCard(
              v,
              icon: const Icon(Icons.search),
              onTap: () {
                setState(() {
                  current = v;
                });
                widget.onChange(v);
              },
            );
          },
        ),
      ],
    );
  }
}
