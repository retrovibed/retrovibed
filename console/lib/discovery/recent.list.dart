import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/library.dart' as lib;
import 'package:retrovibed/media.dart' as media;

typedef FnRecentTap = Future<void> Function(BuildContext context, media.RecentRecordRequest item);

class RecentList extends StatefulWidget {
  const RecentList(
    this.mimetype, {
    super.key,
    this.latest = lib.recent.latest,
    this.tombstone = lib.recent.delete,
    this.onTap = defaultOnTap,
    this.padding = EdgeInsets.zero,
    this.margin = EdgeInsets.zero,
    this.host,
    this.authz,
    this.empty = const Text('Media you watch will appear here', style: TextStyle(color: Colors.grey)),
  });

  final String mimetype;
  final lib.FnRecent latest;
  final lib.FnRecentTombstone tombstone;
  final FnRecentTap onTap;
  final EdgeInsets padding;
  final EdgeInsets margin;
  final String? host;
  final httpx.Option? authz;
  final Widget empty;

  static Future<void> defaultOnTap(BuildContext context, media.RecentRecordRequest item) async {
    final pos = Duration(milliseconds: item.position.toInt());
    final dur = Duration(milliseconds: item.duration.toInt());
    final delta = (dur - pos).compareTo(Duration(seconds: 1));
    final playlist = media.Playlist.of(context);

    playlist?.setPlaylist(
      item.query,
      item.media,
      playlist.autoqueue,
      pos: delta < 0 ? Duration(milliseconds: 0) : Duration(milliseconds: item.position.toInt()),
    );
  }

  @override
  State<RecentList> createState() => _RecentListState();
}

class _RecentListState extends State<RecentList> with ds.Stateful, ds.LoadingState {
  media.RecentSearchResponse _result = media.RecentSearchResponse();

  @override
  void initState() {
    super.initState();
    ds.postframe(() => _load(context));
  }

  @override
  void didUpdateWidget(RecentList oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.mimetype != widget.mimetype) {
      _load(context);
    }
  }

  Future<void> _load(BuildContext context) async {
    setState(() => loading = true);
    return httpx
        .withRetry(
          () => widget.latest(
            lib.recent.request(mimetype: widget.mimetype),
            host: widget.host,
            options: [widget.authz ?? context.authz.meta.request],
          ),
        )
        .then(
          (resp) => setState(() {
            _result = resp;
            loading = false;
          }),
        )
        .catchError((cause) {
          setState(() {
            loading = false;
          });
        }, test: httpx.ErrorsTest.notimplemented)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.http.auto(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        }, test: httpx.ErrorsTest.httpauto)
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    final defaults = ds.Defaults.of(context);
    return ds.Container(
      padding: widget.padding,
      margin: widget.margin,
      ds.loading.Guard(
        loading: loading,
        cause: cause,
        ds.Overlay(
          Column(
            verticalDirection: defaults.isCompact ? VerticalDirection.up : VerticalDirection.down,
            children: _result.items.map((item) {
              final deletion = () {
                return httpx.withRetry(
                  () => widget
                      .tombstone(
                        item.id,
                        host: widget.host,
                        options: [widget.authz ?? context.authz.meta.request],
                      )
                      .then((_) => _load(context)),
                );
              };
              return lib.KnownMediaRowDisplay.future(
                lib.known.autodetect(
                  item.media,
                  get: context.apilibrary.known.get,
                  host: widget.host,
                  options: [widget.authz ?? context.authz.meta.request],
                ),
                onTap: () async => widget.onTap(context, item),
                trailing: [
                  ds.LoadingIconButton.remove(onPressed: deletion),
                ],
              );
            }).toList(),
          ),
          overlay: _result.items.isEmpty ? widget.empty : ds.Empty,
        ),
      ),
    );
  }
}
