import 'package:material_ui/material_ui.dart';
import '../empty.dart';
import '../screens/glow.dart' as g;
import '../screens/overlay.dart' as s;
import 'cause.dart';
import 'stateful.dart';

// shows the nearest cause over its child, a cause is either seeded by the cause prop
// or set by a descendant with context.errors.cause = ...
class Boundary extends StatefulWidget {
  final Widget child;
  final Widget cause;
  final BorderRadius borderRadius;
  final List<BoxShadow> tint;
  final AlignmentGeometry alignment;
  final Clip clipBehavior;

  const Boundary(
    this.child, {
    super.key,
    this.cause = Empty,
    this.borderRadius = BorderRadius.zero,
    this.tint = const [],
    this.alignment = Alignment.center,
    this.clipBehavior = Clip.antiAlias,
  });

  @override
  State<Boundary> createState() => BoundaryState();
}

class BoundaryState extends State<Boundary> with Stateful<Boundary> {
  // callers still pass Error.zero for no error.
  bool get hasError => cause != Empty && cause != Cause.zero;

  void reset() {
    cause = Cause.zero;
  }

  @override
  void initState() {
    super.initState();
    cause = widget.cause;
  }

  @override
  void didUpdateWidget(Boundary old) {
    super.didUpdateWidget(old);
    if (old.cause != widget.cause) cause = widget.cause;
  }

  @override
  Widget build(BuildContext context) {
    return _ErrorsInherited(
      state: this,
      cause: cause,
      // no LayoutBuilder here, the cause covers the child's own size so the size never changes
      // when it appears and menus (IntrinsicWidth) can still measure this.
      child: ClipRRect(
        borderRadius: widget.borderRadius,
        clipBehavior: widget.clipBehavior,
        child: s.Overlay(
          g.Glow(widget.child, tint: hasError ? widget.tint : const [], borderRadius: widget.borderRadius),
          overlay: hasError ? Positioned.fill(child: cause) : Empty,
          alignment: widget.alignment,
        ),
      ),
    );
  }
}

class _ErrorsInherited extends InheritedWidget {
  final BoundaryState state;
  final Widget cause;

  const _ErrorsInherited({
    required this.state,
    required this.cause,
    required super.child,
  });

  @override
  bool updateShouldNotify(_ErrorsInherited old) => cause != old.cause;
}

extension ErrorsContext on BuildContext {
  // the nearest boundary, not legal from initState because it registers a dependency.
  BoundaryState get errors {
    final scope = dependOnInheritedWidgetOfExactType<_ErrorsInherited>();
    assert(scope != null, 'context.errors called with no errors.Boundary ancestor');
    return scope!.state;
  }
}
