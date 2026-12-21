import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/httpx.dart' as httpx;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/ddisc.dart' as ddisc;
import 'package:retrovibed/discovery.dart' as disc;
import 'package:retrovibed/downloads/downloading.scope.dart';
import 'package:retrovibed/media/api.dart' as media;
import 'package:retrovibed/timex.dart' as timex;
import 'api.dart' as api;
import 'known.media.card.dart';

class KnownMediaLocator extends StatefulWidget {
  final api.Known current;
  final Future<api.LocateCreateResponse> Function(api.Locate req, {List<httpx.Option> options}) locate;
  final Future<void> Function(BuildContext context, {List<httpx.Option> options}) ensureP2P;
  final Future<api.RecommendationDeleteResponse> Function(String id, {List<httpx.Option> options}) delete;
  final void Function(api.Known? v) onChange;
  final IconData icon;
  final Widget help;
  final List<Widget> leading;
  final List<Widget> trailing;

  const KnownMediaLocator(
    this.current, {
    super.key,
    this.onChange = ds.fnNoop,
    this.ensureP2P = disc.ensureP2P,
    this.locate = api.locate.create,
    this.delete = api.recommendations.delete,
    this.icon = Icons.download_rounded,
    this.help = ds.HelpScope.None,
    this.leading = const [],
    this.trailing = const [],
  });

  static Widget future(
    Future<api.Known> pending, {
    Key? key,
    void Function(api.Known? v) onChange = ds.fnNoop,
    Future<void> Function(BuildContext context, {List<httpx.Option> options}) ensureP2P = disc.ensureP2P,
    Future<api.LocateCreateResponse> Function(api.Locate req, {List<httpx.Option> options}) locate = api.locate.create,
    Future<api.RecommendationDeleteResponse> Function(String id, {List<httpx.Option> options}) delete =
        api.recommendations.delete,
    IconData icon = Icons.download_rounded,
    Widget help = ds.HelpScope.None,
    List<Widget> leading = const [],
    List<Widget> trailing = const [],
  }) {
    return FutureBuilder<api.Known>(
      future: pending,
      builder: (context, snapshot) {
        return ds.loading.Guard(
          loading: !(snapshot.hasData || snapshot.hasError),
          cause: snapshot.hasError ? ds.errors.http.auto(snapshot.error!) : ds.Cause.zero,
          snapshot.data == null
              ? const SizedBox()
              : KnownMediaLocator(
                  snapshot.data!,
                  key: key,
                  onChange: onChange,
                  ensureP2P: ensureP2P,
                  locate: locate,
                  delete: delete,
                  icon: icon,
                  help: help,
                  trailing: trailing,
                  leading: leading,
                ),
        );
      },
    );
  }

  @override
  State<StatefulWidget> createState() => _KnownMediaLocator();
}

class _KnownMediaLocator extends State<KnownMediaLocator> with ds.Stateful, ds.LoadingState {
  bool _queued = false;

  @override
  void initState() {
    super.initState();
    loading = false;
  }

  void _onTap() async {
    setState(() {
      loading = true;
      cause = ds.Cause.zero;
    });

    final options = [context.authz.meta.request];

    Future<void> complete(Future<void> Function() request) {
      return httpx
          .withRetry(request)
          .then((v) {
            return widget
                .delete(widget.current.id, options: options)
                .catchError((e) => api.RecommendationDeleteResponse.create(), test: httpx.ErrorsTest.err404);
          })
          .then((v) {
            widget.onChange(null);
            setState(() {
              _queued = true;
              loading = false;
            });
          });
    }

    switch (widget.current.source) {
      case ddisc.sources.discovered:
      case ddisc.sources.searchplugin:
        final downloading = context.downloading;
        var started = media.download.empty();
        widget
            .ensureP2P(context, options: options)
            .then(
              (_) => complete(
                () => context.apiddisc.download(widget.current.uid, options: options).then((v) {
                  started = media.Download(
                    media: media.Media(
                      id: v.discovery.id,
                      description: v.discovery.description,
                      mimetype: v.discovery.mimetype,
                    ),
                    bytes: v.discovery.bytes,
                    initiatedAt: timex.formatISO8601(timex.now()),
                  );
                }),
              ),
            )
            // announce the download so the queue displays it even if it finishes before the queue reloads.
            .then((_) {
              downloading.initiated.add(started);
            })
            .catchError((e) {
              setState(() {
                loading = false;
              });
            }, test: disc.consentDeclined)
            .catchError((e) {
              setState(() {
                loading = false;
                cause = ds.errors.http.auto(e, onTap: () => this.cause = ds.Cause.zero);
              });
            }, test: httpx.ErrorsTest.httpauto)
            .catchError((e) {
              setState(() {
                loading = false;
                cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
              });
            });
        break;
      default:
        complete(
              () => widget.locate(
                api.Locate.create()
                  ..knownMediaId = widget.current.uid
                  ..mimetype = widget.current.mimetype
                  ..adult = widget.current.adult,
                options: options,
              ),
            )
            .catchError((e) {
              setState(() {
                loading = false;
                cause = ds.errors.http.auto(e, onTap: () => this.cause = ds.Cause.zero);
              });
            }, test: httpx.ErrorsTest.httpauto)
            .catchError((e) {
              setState(() {
                loading = false;
                cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
              });
            });
    }
  }

  void _onPress() async {
    setState(() {
      loading = true;
      cause = ds.Cause.zero;
    });

    final options = [context.authz.meta.request];

    httpx
        .withRetry(
          () => widget.delete(
            widget.current.id,
            options: options,
          ),
        )
        .then((v) {
          widget.onChange(null);
          setState(() {
            loading = false;
          });
        })
        .catchError((e) {
          widget.onChange(null);
          setState(() {
            loading = false;
          });
        }, test: httpx.ErrorsTest.err404)
        .catchError((e) {
          setState(() {
            loading = false;
            cause = ds.errors.http.auto(e, onTap: () => this.cause = ds.Cause.zero);
          });
        }, test: httpx.ErrorsTest.httpauto)
        .catchError((e) {
          setState(() {
            loading = false;
            cause = ds.errors.cause.unknown(e, onTap: () => this.cause = ds.Cause.zero);
          });
        });
  }

  @override
  Widget build(BuildContext context) {
    return ds.loading.Guard(
      loading: loading,
      cause: cause,
      KnownMediaCard(
        widget.current,
        icon: _queued
            ? ds.transfers.Icon.watch(
                context.downloading.current,
                // only the download of this card's own media counts, anything else in current is not its progress.
                (d) => d.media.id == widget.current.uid
                    ? ds.transfers.percentage(d.downloaded.toDouble(), d.bytes.toDouble())
                    : 0.0,
              )
            : Icon(widget.icon),
        help: widget.help,
        onTap: loading || _queued ? null : _onTap,
        onLongPress: loading ? null : _onPress,
        leading: widget.leading,
        trailing: widget.trailing,
      ),
    );
  }
}
