import 'package:material_ui/material_ui.dart';
import '../flutterx.dart' show postframe;
import '../errors.dart' as errors;
import '../empty.dart';
import 'overlay.dart' as s;

const Widget _icon = const Center(
  child: const CircularProgressIndicator(
    padding: EdgeInsets.all(4),
    backgroundColor: Color.fromARGB(0, 0, 0, 0),
    semanticsLabel: 'Linear progress indicator',
  ),
);

class _Namespace {
  const _Namespace();

  Widget get Icon => _icon;

  Widget Sized({double? width, double? height}) {
    return Container(width: width, height: height, child: _icon);
  }

  LoadingGuardState? of(BuildContext context) {
    return context.findAncestorStateOfType<LoadingGuardState>();
  }

  Widget Guard(
    Widget? child, {
    Key? key,
    Widget overlay = _icon,
    bool loading = false,
    bool maintainState = true,
    bool maintainSize = true,
    bool maintainAnimation = true,
    Widget cause = errors.Cause.zero,
    BorderRadius borderRadius = BorderRadius.zero,
  }) {
    return Loading(
      child,
      key: key,
      overlay: overlay,
      loading: loading,
      maintainState: maintainState,
      maintainSize: maintainSize,
      maintainAnimation: maintainAnimation,
      cause: cause,
      borderRadius: borderRadius,
    );
  }

  Widget Pending(
    Widget? child, {
    Key? key,
    Widget overlay = _icon,
    bool loading = false,
    bool maintainState = true,
    Widget cause = errors.Cause.zero,
    BorderRadius borderRadius = BorderRadius.zero,
  }) {
    return Loading(
      child,
      key: key,
      overlay: overlay,
      loading: loading,
      maintainState: maintainState,
      maintainSize: false,
      maintainAnimation: false,
      cause: cause,
      borderRadius: borderRadius,
    );
  }

  Widget Boundary(
    Widget child, {
    Key? key,
    bool loading = true,
    Widget cause = errors.Cause.zero,
    String origin = 'unknown',
  }) {
    return _LoadingBoundary(
      child,
      key: key,
      loading: loading,
      cause: cause,
      origin: origin,
    );
  }
}

const _Namespace loading = _Namespace();

class Loading extends StatefulWidget {
  final Widget? child;
  final bool loading;
  final bool maintainState;
  final bool maintainAnimation;
  final bool maintainSize;
  final Widget overlay;
  final Widget cause;
  final BorderRadius borderRadius;

  const Loading(
    this.child, {
    super.key,
    required this.overlay,
    required this.loading,
    required this.maintainState,
    required this.maintainSize,
    required this.maintainAnimation,
    required this.cause,
    required this.borderRadius,
  });

  @override
  State<Loading> createState() => LoadingGuardState();
}

class LoadingGuardState extends State<Loading> {
  int _count = 0;
  bool get loading => widget.loading || _count > 0;

  void setState(VoidCallback fn) {
    if (!mounted) return;
    super.setState(fn);
  }

  void delta(int d, [String origin = 'unknown']) {
    debugPrint('LoadingGuard.delta: origin=$origin delta=$d count=$_count -> ${_count + d}');
    _count += d;
    assert(_count >= 0, 'LoadingGuard: decrement() called without a matching increment()');
    postframe(() => setState(() {}));
  }

  @override
  Widget build(BuildContext context) {
    final Widget _overlay = loading ? widget.overlay : Empty;

    return errors.errors.Boundary(
      cause: widget.cause,
      s.Overlay(
        Visibility(
          visible: !loading,
          maintainState: widget.maintainState,
          maintainAnimation: widget.maintainAnimation,
          maintainSize: widget.maintainSize,
          child: widget.child ?? Empty,
        ),
        overlay: _overlay,
        borderRadius: widget.borderRadius,
      ),
    );
  }
}

class _LoadingBoundary extends StatefulWidget {
  final Widget child;
  final Widget cause;
  final bool loading;
  final String origin;
  const _LoadingBoundary(
    this.child, {
    super.key,
    required this.loading,
    required this.cause,
    required this.origin,
  });

  @override
  State<_LoadingBoundary> createState() => _LoadingBoundaryState();
}

class _LoadingBoundaryState extends State<_LoadingBoundary> {
  LoadingGuardState? _guard;

  @override
  void initState() {
    super.initState();
    _guard = loading.of(context);
    if (widget.loading) _guard?.delta(1, widget.origin);
  }

  @override
  void didUpdateWidget(_LoadingBoundary old) {
    super.didUpdateWidget(old);
    if (old.loading == widget.loading) return;
    _guard?.delta(widget.loading ? 1 : -1, widget.origin);
  }

  @override
  void dispose() {
    if (widget.loading) _guard?.delta(-1, widget.origin);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => errors.errors.Boundary(widget.child, cause: widget.cause);
}
