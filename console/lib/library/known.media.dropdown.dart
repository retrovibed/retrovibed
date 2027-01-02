import 'dart:math' as math;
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
import 'known.media.row.display.dart';
import './api.dart' as api;
import './api.scope.dart';

class KnownMediaDropdown extends StatefulWidget {
  final TextEditingController? controller;
  final FocusNode? focus;
  final String current;
  final String mimetype;
  final String query;
  // when there's no media to show, load the search results instead of waiting to be asked.
  final bool autosearch;
  final Future<api.Known?> Function(api.Known? k) onChange;
  const KnownMediaDropdown({
    super.key,
    this.controller,
    this.focus,
    this.current = "",
    this.onChange = ds.fnAsyncPassthrough,
    this.mimetype = "",
    this.query = "",
    this.autosearch = false,
  });

  // Applies [known] to [current] and fires the library metadatasync
  // endpoint, returning the server-updated [Media].  When [known] doesn't
  // change the known-media ID of [current] (closed or confirmed as is),
  // returns the unmodified [current].
  static Future<_media.Media> _sync(
    List<httpx.Option> authOptions,
    _media.Media current,
    api.Known? known, {
    required api.FnLibraryMetadataSync libraryMetadataSync,
  }) {
    final next = known?.uid ?? uuidx.min();
    final cleared = uuidx.isMinMax(uuidx.fromString(next)) && uuidx.isMinMax(uuidx.fromString(current.knownMediaId));
    if (cleared || next == current.knownMediaId) {
      return Future.value(current);
    }
    final updated = current..knownMediaId = next;
    return libraryMetadataSync(updated.id, updated, options: authOptions).then((v) => v.media);
  }

  static Future<void> Function() modal(
    BuildContext context,
    _media.Media current, {
    String mimetype = "",
    bool autosearch = false,
    void Function(_media.Media) onChange = ds.fnNoop,
  }) {
    return () {
      // Capture auth and the api while the caller's context is still valid (modal opening).
      final authOptions = [context.authz.meta.request];
      final libraryMetadataSync = context.apimedia.media.metadatasync;
      // the modal's area can be shorter than the screen allows for, exceeding it scrolls.
      // the space the node is offered, which the modal covers even when its child is smaller.
      final node = ds.modals.of(context)?.context.findRenderObject() as RenderBox?;
      final area = node?.constraints.maxHeight ?? double.infinity;
      return ds.modals.asyncfn<void>(
        context,
        // the modal centers its content and the row and search results differ in height,
        // a fixed height keeps the top, and the compact search bar, in place.
        (completion) => Builder(
          builder: (context) {
            final height = math.min(area, ds.Defaults.modal(context).maxHeight);

            return ds.Container(
              alignment: Alignment.topCenter,
              constraints: BoxConstraints(maxWidth: 512.0, minHeight: height, maxHeight: height),
              KnownMediaDropdown(
                current: current.knownMediaId,
                query: current.description,
                mimetype: mimetype,
                autosearch: autosearch,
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
            );
          },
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
  // used when the caller doesn't provide a controller.
  final TextEditingController _input = TextEditingController();
  TextEditingController get controller => widget.controller ?? _input;

  Future<void> refresh(api.KnownSearchRequest req) {
    return context.apilibrary.known
        .search(req..mimetype = widget.mimetype, options: [context.authz.meta.request])
        .then((v) {
          setState(() {
            _res = v;
            loading = false;
          });
          widget.focus?.requestFocus();
          ds.textediting.refocus(controller);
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

  // there's no media to show, leave the user with the search bar.
  Future<void> unmatched() {
    if (widget.autosearch) return refresh(_res.next);
    setState(() => loading = false);
    return Future.value();
  }

  Future<void> prefill() {
    if (widget.query.isEmpty) return unmatched();

    return context.apilibrary.known
        .match(
          api.KnownMatchRequest(query: widget.query, mimetype: widget.mimetype),
          options: [context.authz.meta.request],
        )
        .then(
          (v) {
            if (!v.hasKnown()) return unmatched();
            setState(() {
              current = v.known;
              loading = false;
            });
          },
          onError: (e) {
            print("DEBUG known match failed: ${e}");
            return unmatched();
          },
        );
  }

  @override
  void initState() {
    super.initState();

    if (controller.text.isEmpty) controller.text = widget.query;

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
              current = w.known;
              loading = false;
            }),
          )
          // the identity no longer exists, look for another one.
          .catchError((cause) => prefill(), test: httpx.ErrorsTest.err404)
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
  void dispose() {
    _input.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (current != null) {
      final defaults = ds.Defaults.of(context);
      final colors = Theme.of(context).colorScheme;
      final inset = defaults.padding / 4;

      // the row is a split button: pressing it keeps the media, the menu does everything else.
      return ds.Container(
        padding: defaults.padding,
        // selectable text would replace the button's cursor with a text cursor.
        SelectionContainer.disabled(
          // the menu takes the split's width, which it only knows from its constraints.
          child: LayoutBuilder(
            builder: (context, row) => ds.buttons.Split(
              constraints: BoxConstraints.tightFor(width: row.maxWidth, height: 48 + inset.vertical),
              // help only explains the primary action, the menu still opens in help mode.
              current: ds.Help(
                // help loosens the constraints, expand so the button still fills the split.
                SizedBox.expand(
                  child: Tooltip(
                    message: "use this media",
                    child: OutlinedButton(
                      style: OutlinedButton.styleFrom(
                        foregroundColor: colors.onSurface,
                        iconColor: colors.primary,
                        padding: EdgeInsets.symmetric(horizontal: inset.left),
                      ),
                      onPressed: () => widget.onChange(current),
                      child: Row(
                        spacing: defaults.spacing,
                        children: [
                          KnownMediaRowDisplay.poster(context, current!),
                          Expanded(child: Text(current!.description, overflow: TextOverflow.ellipsis)),
                          const Icon(Icons.check_circle),
                        ],
                      ),
                    ),
                  ),
                ),
                const ds.Hint(Text("use this as the media metadata")),
              ),
              // the items expand for the same reason as the primary action.
              children: [
                ds.Help(
                  SizedBox(
                    width: double.infinity,
                    child: Tooltip(
                      message: "search for different media",
                      child: MenuItemButton(
                        leadingIcon: const Icon(Icons.search),
                        onPressed: () {
                          setState(() {
                            current = null;
                          });
                          refresh(_res.next);
                        },
                        child: const Text("search"),
                      ),
                    ),
                  ),
                  const ds.Hint(Text("look for a different media metadata")),
                ),
                // removing an existing identity clears it, removing a match leaves the media as is.
                if (current!.uid == widget.current)
                  ds.Help(
                    SizedBox(
                      width: double.infinity,
                      child: Tooltip(
                        message: "remove the media metadata",
                        child: MenuItemButton(
                          leadingIcon: const Icon(Icons.delete),
                          onPressed: () => widget.onChange(null),
                          child: const Text("remove"),
                        ),
                      ),
                    ),
                    const ds.Hint(Text("remove the media metadata")),
                  )
                else
                  ds.Help(
                    SizedBox(
                      width: double.infinity,
                      child: Tooltip(
                        message: "close without using this match",
                        child: MenuItemButton(
                          leadingIcon: const Icon(Icons.delete),
                          // keeps whatever identity the media already has.
                          onPressed: () => widget.onChange(
                            uuidx.isMinMax(uuidx.fromString(widget.current)) ? null : api.Known(uid: widget.current),
                          ),
                          child: const Text("remove"),
                        ),
                      ),
                    ),
                    const ds.Hint(Text("close without using this match, the media is left as it is")),
                  ),
              ],
            ),
          ),
        ),
      );
    }

    final defaults = ds.Defaults.of(context);

    // the search only appears when there's nothing to show. it isn't built while
    // resolving, a hidden search bar would miss its autofocus.
    return ds.Container(
      padding: defaults.padding,
      ds.loading.Pending(
        loading: loading,
        maintainState: false,
        Column(
          mainAxisSize: MainAxisSize.min,
          verticalDirection: defaults.isCompact ? VerticalDirection.up : VerticalDirection.down,
          children: [
            ds.SearchTray(
              input: ds.SearchTray.kInput.copyWith(hintText: "search known media"),
              controller: controller,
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
              // closing keeps the existing identity, removing it is explicit.
              tuning: ds.LoadingIconButton.close(
                help: const ds.Hint(Text("close without changing the media metadata")),
                onPressed: () async {
                  widget.onChange(
                    uuidx.isMinMax(uuidx.fromString(widget.current)) ? current : api.Known(uid: widget.current),
                  );
                },
              ),
            ),
            // compact screens fill the height, pinning the search bar to the bottom. the
            // grid runs bottom up there, reversing opens it at the first result.
            Flexible(
              fit: defaults.isCompact ? FlexFit.tight : FlexFit.loose,
              child: SingleChildScrollView(
                reverse: defaults.isCompact,
                child: ds.Grid(
                  children: _res.items,
                  loading: loading,
                  cause: cause,
                  (context, v) {
                    return KnownMediaCard(
                      v,
                      icon: const Icon(Icons.check_circle),
                      help: const ds.Hint(Text("use this as the media metadata")),
                      onTap: () {
                        setState(() {
                          current = v;
                        });
                        widget.onChange(v);
                      },
                    );
                  },
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
