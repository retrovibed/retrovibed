import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/authn.dart' as authn;
import 'package:retrovibed/designkit.dart' as ds;
import 'package:retrovibed/uuidx.dart' as uuidx;
import 'package:retrovibed/media/api.dart' as api;
import 'downloading.scope.dart';

// owns the downloading notifier and keeps it current by polling for active downloads, so anything
// beneath it (the library views, the player controls) can listen to context.downloading.
class Ancestor extends StatefulWidget {
  final Widget child;
  final Duration interval;
  final api.FnDownloadSearch apidownloading;

  const Ancestor(
    this.child, {
    super.key,
    this.interval = const Duration(seconds: 5),
    this.apidownloading = api.discovered.downloading,
  });

  @override
  State<Ancestor> createState() => _AncestorState();
}

class _AncestorState extends State<Ancestor> {
  final DownloadingNotifier _downloading = ValueNotifier(Future.value(const []));
  Timer _timer = Timer(Duration.zero, () {});
  // hash of the active download ids last published.
  String _hash = uuidx.md5x('');

  void _poll() {
    if (!mounted) return;
    widget
        .apidownloading(
          api.discoveredsearch.request(limit: 128),
          options: [authn.request(authn.AuthzCache.meta(context))],
        )
        .then((v) {
          if (!mounted) return;
          final active = v.items.where((d) => api.download.downloading(d) && !api.download.paused(d)).toList();
          final hash = uuidx.md5x((active.map((d) => d.media.id).toList()..sort()).join(','));
          // DownloadQueue reloads on every change, only publish when the set of active downloads changed.
          if (hash == _hash) return;
          _hash = hash;
          _downloading.value = Future.value(active);
        })
        .catchError((cause) {
          debugPrint("unable to poll active downloads: $cause");
        });
  }

  @override
  void initState() {
    super.initState();
    _timer = Timer.periodic(widget.interval, (_) => _poll());
    ds.postframe(_poll);
  }

  @override
  void dispose() {
    _timer.cancel();
    _downloading.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return DownloadingScope(downloading: _downloading, child: widget.child);
  }
}
