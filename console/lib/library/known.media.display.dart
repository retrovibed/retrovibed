import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/library/known.media.card.dart';
import 'package:retrovibed/media/media.pb.dart';
import 'package:retrovibed/media.dart' as _media;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/mimex.dart' as mimex;
import 'package:retrovibed/httpx.dart' as httpx;
import 'api.dart' as api;
import 'api.scope.dart';
import 'known.media.source.dart';

class KnownMediaDisplay extends StatefulWidget {
  final Future<api.Known> pending;
  final _media.Media media;
  final GestureTapCallback? onTap;
  final GestureTapCallback? onDoubleTap;
  final void Function()? onSettings;
  final void Function(_media.Media upd)? onChange;
  final List<Widget> trailing;
  final bool highlighted;
  final Widget help;
  final BoxConstraints? constraints;

  const KnownMediaDisplay(
    this.pending, {
    super.key,
    this.onTap,
    this.onDoubleTap,
    this.onSettings,
    this.onChange,
    this.trailing = const [],
    this.highlighted = false,
    this.help = ds.HelpScope.None,
    this.constraints,
    required this.media,
  });

  factory KnownMediaDisplay.missing(
    Media m, {
    Key? key,
    GestureTapCallback? onTap,
    GestureTapCallback? onDoubleTap,
    void Function()? onSettings,
    void Function(_media.Media upd)? onChange,
    List<Widget> trailing = const [],
    bool highlighted = false,
    Widget help = ds.HelpScope.None,
    BoxConstraints? constraints,
  }) {
    return KnownMediaDisplay(
      api.known.autodetect(m),
      media: m,
      key: key ?? ValueKey(m.id),
      onTap: onTap,
      onDoubleTap: onDoubleTap,
      onSettings: onSettings,
      onChange: onChange,
      trailing: trailing,
      highlighted: highlighted,
      help: help,
      constraints: constraints,
    );
  }

  factory KnownMediaDisplay.auto(
    BuildContext context,
    Media m, {
    Key? key,
    GestureTapCallback? onTap,
    GestureTapCallback? onDoubleTap,
    void Function()? onSettings,
    void Function(_media.Media upd)? onChange,
    List<Widget> trailing = const [],
    bool highlighted = false,
    Widget help = ds.HelpScope.None,
    BoxConstraints? constraints,
  }) {
    final resolvedKey = key ?? ValueKey(uuidx.md5x("${m.id}.${m.updatedAt}"));

    if (uuidx.isMinMax(uuidx.fromString(m.knownMediaId))) {
      return KnownMediaDisplay.missing(
        m,
        key: resolvedKey,
        onTap: onTap,
        onDoubleTap: onDoubleTap,
        onSettings: onSettings,
        onChange: onChange,
        trailing: trailing,
        highlighted: highlighted,
        help: help,
        constraints: constraints,
      );
    }

    // resolve context dependent values eagerly, the fetch closure runs asynchronously
    // (behind a lock) and the widget may be deactivated by then.
    final apilibrary = context.apilibrary;
    final authz = context.authz.meta.request;

    return KnownMediaDisplay(
      api.known
          .cached(
            m.knownMediaId,
            () => apilibrary.known.get(
              m.knownMediaId,
              options: [authz],
            ),
          )
          .then((w) => (w.known..description = m.description)),
      media: m,
      key: resolvedKey,
      onTap: onTap,
      onDoubleTap: onDoubleTap,
      onSettings: onSettings,
      onChange: onChange,
      trailing: trailing,
      highlighted: highlighted,
      help: help,
      constraints: constraints,
    );
  }

  static const hintPlayMedia = ds.Hint(
    Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text("tap — play media item and auto-generate a playlist from results"),
        Text("long press — show or hide additional controls"),
        Text("settings — edit metadata, tags, and playback options"),
      ],
    ),
  );

  static const hintReleases = ds.Hint(
    Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text("Newly released media discovered through content partnerships."),
        Text("Hover over the card to reveal a summary and the download icon."),
        Text("Tap the card to add it to your library."),
      ],
    ),
  );

  static const hintRecommendations = ds.Hint(
    Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text("Suggested content for you."),
        Text("Hover over a card to reveal a summary and the download icon."),
        Text("Tap the card to add the item to your library."),
        Text("Long Tap the card to clear the recommendation"),
        Text("Use the refresh button to generate a new set of recommendations."),
      ],
    ),
  );

  static _KnownMediaDisplayState? of(BuildContext context) {
    return context.findAncestorStateOfType<_KnownMediaDisplayState>();
  }

  @override
  State<StatefulWidget> createState() => _KnownMediaDisplayState();
}

class _KnownMediaDisplayState extends State<KnownMediaDisplay> with ds.Stateful, ds.LoadingState {
  final hovered = ValueNotifier(false);

  api.Known current = api.Known(
    id: "",
    description: "",
    summary: "",
    rating: 0.0,
    image: "",
  );

  @override
  void initState() {
    super.initState();
    widget.pending
        .then((v) {
          setState(() {
            current = v;
            loading = false;
          });
        })
        .catchError((cause) {
          setState(() {
            current = api.known.frommedia(widget.media);
            loading = false;
          });
        }, test: httpx.ErrorsTest.err404)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  @override
  void dispose() {
    hovered.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return ds.errors.Boundary(
      cause: cause,
      KnownMediaCard(
        current,
        highlighted: widget.highlighted,
        hovered: hovered,
        help: widget.help,
        constraints: widget.constraints,
        onTap: widget.onTap,
        onDoubleTap: widget.onDoubleTap,
        onLongPress: () {
          setState(() => hovered.value = !hovered.value);
        },
        icon: Icon(mimex.icon(widget.media.mimetype)),
        trailing: [
          Flexible(
            child: ds.layout(
              (context, constraints) {
                final defaults = ds.Defaults.of(context);
                return Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    if (constraints.maxWidth >= 260) ds.Rating(rating: current.rating),
                    Flexible(child: KnownMediaSource(current)),
                    _media.ButtonArchive(current: widget.media, onChange: widget.onChange),
                    ds.LoadingIconButton(
                      tooltip: "download this file to your downloads folder",
                      onPressed: _media.DownloadAction(context, widget.media),
                      icon: Icon(Icons.download),
                    ),
                    ds.LoadingIconButton(
                      tooltip: "file information and management",
                      onPressed: ds.LoadingIconButton.convert(widget.onSettings),
                      icon: Icon(Icons.tune),
                    ),
                    if (defaults.mobile)
                      ds.LoadingIconButton.info(
                        tooltip: "show media details",
                        toggled: hovered.value,
                        onPressed: () async => setState(() => hovered.value = !hovered.value),
                      ),
                    ...widget.trailing,
                  ],
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}
