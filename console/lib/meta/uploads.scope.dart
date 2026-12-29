import 'dart:async';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/httpx.dart' as httpx;

// used to track ongoing transfers
class UploadScope extends StatefulWidget {
  final Widget child;
  final Duration delay;
  final List<httpx.UploadProgress> initial;
  const UploadScope(this.child, {super.key, this.delay = Durations.extralong4, this.initial = const []});

  @override
  State<UploadScope> createState() => _UploadState(
    uploading: initial.fold({}, (Map<String, httpx.UploadProgress> m, httpx.UploadProgress v) {
      m[v.$1] = v;
      return m;
    }),
  );
}

// handed out by context.uploading: pass `progress` into httpx.uploadable (or a
// wrapper) to report an upload, read `list` to see every upload in flight as of
// the last progress event and `current` for the latest progress event. `remove`
// drops an entry from `list` (e.g. to dismiss it from the UI); it does not cancel
// the underlying HTTP request, the progress event's `cancel` does that.
class UploadState {
  final StreamSink<httpx.UploadProgress> progress;
  final List<httpx.UploadProgress> list;
  final httpx.UploadProgress? current;
  final void Function(String id) remove;
  const UploadState(this.progress, this.list, this.current, this.remove);
}

class _UploadState extends State<UploadScope> {
  final StreamController<httpx.UploadProgress> _progress = StreamController<httpx.UploadProgress>.broadcast();
  // keyed by id, insertion ordered.
  final Map<String, httpx.UploadProgress> _uploading;
  httpx.UploadProgress? _current;
  _UploadState({Map<String, httpx.UploadProgress> uploading = const {}}) : this._uploading = uploading;
  @override
  void initState() {
    super.initState();
    _progress.stream.listen((event) {
      setState(() {
        _uploading[event.$1] = event;
        _current = event;
      });
      if (event.$4 == event.$5) {
        Future.delayed(widget.delay).then((_) {
          // the scope can be removed before the completed upload is cleared.
          if (!mounted) return;
          setState(() {
            _uploading.removeWhere((id, evt) => evt.$4 == evt.$5);
          });
        });
      }
    });
  }

  @override
  void dispose() {
    _progress.close();
    super.dispose();
  }

  void _remove(String id) {
    setState(() {
      _uploading.remove(id);
    });
  }

  @override
  Widget build(BuildContext context) {
    // a fresh list each build, so updateShouldNotify sees a new reference and
    // actually notifies dependents; _uploading itself is mutated in place.
    return _UploadInherited(
      state: UploadState(_progress.sink, List.unmodifiable(_uploading.values), _current, _remove),
      child: widget.child,
    );
  }
}

class _UploadInherited extends InheritedWidget {
  final UploadState state;
  const _UploadInherited({required this.state, required super.child});

  @override
  bool updateShouldNotify(_UploadInherited oldWidget) =>
      state.list != oldWidget.state.list || state.current != oldWidget.state.current;
}

extension UploadingContext on BuildContext {
  UploadState get uploading {
    final scope = dependOnInheritedWidgetOfExactType<_UploadInherited>();
    assert(scope != null, 'context.uploading called with no UploadScope ancestor');
    return scope!.state;
  }
}
