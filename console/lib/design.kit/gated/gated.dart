import 'package:material_ui/material_ui.dart';
import '../screens/guarded.dart';
import 'scope.dart';

// Gated shows [overlay] in place of [child] until [cacheid] is set in the nearest [GatedScope].
// used for notifications and onboarding that should only be shown a single time.
class Gated extends StatelessWidget {
  final Widget child;
  final Widget overlay;
  final String cacheid;

  const Gated(
    this.child, {
    super.key,
    required this.cacheid,
    required this.overlay,
  });

  @override
  Widget build(BuildContext context) {
    return StreamBuilder<bool>(
      initialData: context.gated.get(cacheid),
      stream: context.gated.watch(cacheid),
      builder: (context, seen) => Guarded(
        child: child,
        overlay: overlay,
        enabled: !seen.data!,
      ),
    );
  }
}
