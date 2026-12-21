import 'dart:async';
import 'package:collection/collection.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/media/api.dart' as api;
import 'package:retrovibed/media/api.scope.dart' as api;
import 'download.watch.dart';
import 'downloading.scope.dart';

class DownloadQueue extends StatefulWidget {
  final ValueNotifier<Future<List<api.Download>>> queue;
  final Duration interval;
  final Duration minCompletedDisplay;
  const DownloadQueue(
    this.queue, {
    super.key,
    this.interval = const Duration(milliseconds: 5000),
    this.minCompletedDisplay = const Duration(seconds: 15),
  });

  @override
  State<DownloadQueue> createState() => _DownloadQueue();
}

class _DownloadQueue extends State<DownloadQueue> with ds.Stateful, ds.LoadingState {
  List<api.Download> _pending = [];
  final StreamController<api.Download> _updates = StreamController<api.Download>.broadcast();
  StreamSubscription<api.Download> _subscription = const Stream<api.Download>.empty().listen(null);
  StreamSubscription<api.Download> _initiated = const Stream<api.Download>.empty().listen(null);

  @override
  void dispose() {
    widget.queue.removeListener(_load);
    _subscription.cancel();
    _initiated.cancel();
    _updates.close();
    super.dispose();
  }

  void _onItemCompleted(api.Download finished) {
    Future.delayed(widget.minCompletedDisplay, () {
      setState(() {
        _pending = ds.fnOnChange(_pending, finished, (d) => d.media.id == finished.media.id);
      });
      // queue drained, check for any remaining active downloads.
      if (_pending.where(api.download.downloading).isEmpty) _load();
    });
  }

  void _load() {
    setState(() {
      loading = true;
    });
    widget.queue.value
        .then(
          (_) => context.apimedia.discovered.downloading(
            api.discoveredsearch.request(limit: 128),
            options: [context.authz.meta.request],
          ),
        )
        .then((v) => v.items)
        .then((list) {
          setState(() {
            _pending = list;
            loading = false;
          });
        })
        .catchError((cause) {
          setState(() {
            this.cause = ds.errors.cause.unknown(cause, onTap: () => this.cause = ds.Cause.zero);
            loading = false;
          });
        });
  }

  @override
  void initState() {
    super.initState();
    widget.queue.addListener(_load);
    _initiated = context.downloading.initiated.stream.listen((v) {
      setState(() {
        _pending = ds.fnOnChangeOrInsert(_pending, v, (d) => d.media.id == v.media.id);
      });
    });
    _subscription = _updates.stream.listen((v) {
      // completion is handled by onCompleted, replacing the item here would change the completed display hold.
      if (api.download.completed(v)) return;
      if (api.download.paused(v)) return _load();
      setState(() {
        _pending = ds.fnOnChange(_pending, v, (d) => d.media.id == v.media.id);
      });
    });
    ds.postframe(() => _load());
  }

  @override
  Widget build(BuildContext context) {
    final downloading = _pending.where(api.download.downloading).sorted((a, b) => b.downloaded.compareTo(a.downloaded));
    return ds.loading.Guard(
      loading: loading,
      cause: cause,
      ds.errors.Boundary(
        downloading.isEmpty
            ? const SizedBox.shrink()
            : Builder(
                builder: (context) {
                  final item = downloading.first;
                  return ds.Container(
                    key: ValueKey("${item.media.id}.${item.media.updatedAt}"),
                    RefreshingDownload(
                      current: item,
                      interval: widget.interval,
                      updates: _updates,
                      onCompleted: _onItemCompleted,
                    ),
                  );
                },
              ),
      ),
    );
  }
}
