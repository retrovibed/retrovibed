import 'package:material_ui/material_ui.dart';
import '../empty.dart';
import 'overlay.dart' as s;

class LoadingSurface extends StatelessWidget {
  final Widget? child;
  final bool loading;
  final bool maintainState;
  final bool maintainAnimation;
  final bool maintainSize;
  final Widget overlay;
  final BorderRadius borderRadius;

  const LoadingSurface(
    this.child, {
    super.key,
    required this.overlay,
    this.loading = false,
    this.maintainState = true,
    this.maintainSize = true,
    this.maintainAnimation = true,
    this.borderRadius = BorderRadius.zero,
  });

  @override
  Widget build(BuildContext context) {
    final Widget _overlay = loading ? overlay : Empty;

    return s.Overlay(
      Visibility(
        visible: !loading,
        maintainState: maintainState,
        maintainAnimation: maintainAnimation,
        maintainSize: maintainSize,
        child: child ?? Empty,
      ),
      overlay: _overlay,
      borderRadius: borderRadius,
    );
  }
}
