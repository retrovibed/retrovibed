import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/library.dart' as lib;
import 'package:retrovibed/media.dart' as media;
import 'recent.edit.dart';

class Recent extends StatefulWidget {
  final EdgeInsets margin;
  const Recent(
    this.mimetype, {
    super.key,
    this.margin = EdgeInsets.zero,
  });

  final String mimetype;

  @override
  State<Recent> createState() => _RecentState();
}

class _RecentState extends State<Recent> with ds.Stateful, ds.LoadingState {
  media.RecentSearchResponse _result = media.RecentSearchResponse();

  @override
  void initState() {
    super.initState();
    ds.postframe(() => _load(context));
  }

  @override
  void didUpdateWidget(Recent oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.mimetype != widget.mimetype) {
      _load(context);
    }
  }

  Future<void> _load(BuildContext context) async {
    setState(() => loading = true);
    return httpx
        .withRetry(
          () => context.apilibrary.recent.latest(
            lib.recent.request(mimetype: widget.mimetype),
            options: [context.authz.meta.request],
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
    return ds.Carousel(
      margin: widget.margin,
      title: const Text('Continue'),
      constraints: BoxConstraints.tightForFinite(height: 256),
      background: ds.Repeat(() => lib.KnownMediaCard(lib.Known(), icon: ds.Empty)),
      empty: Text(
        'Media you watch will appear here',
        style: TextStyle(color: Colors.grey),
      ),
      items: _result.items.map((item) {
        final deletion = () {
          return httpx.withRetry(
            () => context.apilibrary.recent
                .delete(item.id, options: [context.authz.meta.request])
                .then((_) => _load(context)),
          );
        };
        return lib.KnownMediaCard.future(
          lib.known.autodetect(item.media, get: context.apilibrary.known.get, options: [context.authz.meta.request]),
          onTap: () {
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
          },
          onLongPress: deletion,
          onSecondaryTap: () => ds.modals.push(
            context,
            RecentEdit(item, constraints: const BoxConstraints(maxWidth: 400)),
          ),
        );
      }).toList(),
      loading: loading,
      cause: cause,
    );
  }
}
