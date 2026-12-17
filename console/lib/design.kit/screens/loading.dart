import 'package:material_ui/material_ui.dart';
import '../errors.dart' as errors;
import '../empty.dart';
import 'loading.guard.dart';

class Loading extends StatelessWidget {
  static const Widget Icon = const Center(
    child: const CircularProgressIndicator(
      padding: EdgeInsets.all(4),
      backgroundColor: Color.fromARGB(0, 0, 0, 0),
      semanticsLabel: 'Linear progress indicator',
    ),
  );

  static Widget Sized({double? width, double? height}) {
    return Container(width: width, height: height, child: Icon);
  }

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
    this.overlay = Loading.Icon,
    this.loading = false,
    this.maintainState = true,
    this.maintainSize = true,
    this.maintainAnimation = true,
    this.cause = errors.Error.zero,
    this.borderRadius = BorderRadius.zero,
  });

  @override
  Widget build(BuildContext context) {
    return LoadingGuard(
      LoadingBoundary(
        child ?? Empty,
        loading: loading,
        cause: cause,
        origin: 'Loading',
      ),
      overlay: overlay,
      borderRadius: borderRadius,
      maintainState: maintainState,
      maintainAnimation: maintainAnimation,
      maintainSize: maintainSize,
    );
  }
}
