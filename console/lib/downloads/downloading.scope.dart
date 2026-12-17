import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/media/api.dart' as api;
import 'package:retrovibed/media/api.scope.dart' as api;

typedef DownloadingNotifier = ValueNotifier<Future<List<api.Download>>>;

// the downloading state handed out by context.downloading.
class Downloading {
  // writers assign a new future to refresh the queue, DownloadQueue listens and reloads.
  final DownloadingNotifier list;

  // the active download furthest along (api.download.empty() when none), kept live by a socket to it.
  final ValueNotifier<api.Download> current;

  const Downloading(this.list, this.current);
}

// used to track ongoing downloads. polls for the active downloads, publishing context.downloading.list when the
// set changes, and keeps a socket open to the one furthest along to keep context.downloading.current live.
class DownloadingScope extends StatefulWidget {
  final Widget child;
  final Duration interval;

  const DownloadingScope(
    this.child, {
    super.key,
    this.interval = const Duration(seconds: 5),
  });

  @override
  State<DownloadingScope> createState() => _DownloadingState();
}

class _DownloadingState extends State<DownloadingScope> {
  final Downloading _downloading = Downloading(
    ValueNotifier(Future.value(const [])),
    ValueNotifier<api.Download>(api.download.empty()),
  );
  Timer _timer = Timer(Duration.zero, () {});
  // hash of the active download ids last published.
  String _hash = uuidx.md5x('');
  // the socket to the current download, and which watch it belongs to so stale reconnects stop.
  StreamSubscription<api.Download>? _socket;
  String _watching = '';
  int _generation = 0;

  bool _active(api.Download d) => api.download.downloading(d) && !api.download.paused(d);

  double _progress(api.Download d) => d.bytes.toInt() > 0 ? d.downloaded.toInt() / d.bytes.toInt() : 0.0;

  void _update(api.Download v) {
    if (!mounted || v.media.id != _watching) return;
    // a download that completed or paused is no longer current, the next poll picks the next one.
    _downloading.current.value = _active(v) ? v : api.download.empty();
  }

  void _connect(String id, int generation) {
    if (!mounted || generation != _generation) return;
    context.apimedia.discovered
        .watch(
          id,
          options: [context.authz.meta.request],
          endpoint: () => context.endpoint.current.hostname,
        )
        .then((socket) {
          final c = Completer<void>();
          _socket?.cancel();
          _socket = socket.listen(_update, cancelOnError: true, onError: c.completeError, onDone: c.complete);
          return c.future;
        })
        .catchError((cause) {
          debugPrint("download socket closed, reconnecting: $cause");
        })
        .whenComplete(() => Future.delayed(widget.interval, () => _connect(id, generation)));
  }

  // follow the download furthest along, switching the socket when another overtakes it.
  void _follow(api.Download? furthest) {
    final id = furthest?.media.id ?? '';
    if (id == _watching) return;
    _watching = id;
    _generation++;
    _socket?.cancel();
    _socket = null;
    _downloading.current.value = furthest ?? api.download.empty();
    if (furthest != null) _connect(id, _generation);
  }

  void _poll() {
    if (!mounted) return;
    context.apimedia.discovered
        .downloading(
          api.discoveredsearch.request(limit: 128),
          options: [context.authz.meta.request],
          endpoint: () => context.endpoint.current.hostname,
        )
        .then((v) {
          if (!mounted) return;
          final active = v.items.where(_active).toList();
          api.Download? furthest;
          for (final d in active) {
            if (furthest == null || _progress(d) > _progress(furthest)) furthest = d;
          }
          _follow(furthest);
          final hash = uuidx.md5x((active.map((d) => d.media.id).toList()..sort()).join(','));
          // DownloadQueue reloads on every change, only publish when the set of active downloads changed.
          if (hash == _hash) return;
          _hash = hash;
          _downloading.list.value = Future.value(active);
        })
        .catchError((cause) {
          debugPrint("unable to poll active downloads: $cause");
        });
  }

  @override
  void initState() {
    super.initState();
    // cancel the placeholder the field initializer created, otherwise it is orphaned and left pending.
    _timer.cancel();
    _timer = Timer.periodic(widget.interval, (_) => _poll());
    ds.postframe(_poll);
  }

  @override
  void dispose() {
    _timer.cancel();
    _generation++;
    _socket?.cancel();
    _downloading.list.dispose();
    _downloading.current.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return _DownloadingInherited(downloading: _downloading, child: widget.child);
  }
}

class _DownloadingInherited extends InheritedWidget {
  final Downloading downloading;
  const _DownloadingInherited({required this.downloading, required super.child});

  // the notifiers are owned by the scope and their identity is stable, consumers listen to the notifiers
  // themselves, so the lookup is deliberately not a dependency. this keeps it legal from initState and callbacks.
  @override
  bool updateShouldNotify(_DownloadingInherited old) => downloading != old.downloading;
}

extension DownloadingContext on BuildContext {
  Downloading get downloading {
    final scope = getInheritedWidgetOfExactType<_DownloadingInherited>();
    assert(scope != null, 'context.downloading called with no DownloadingScope ancestor');
    return scope!.downloading;
  }
}
