import 'package:material_ui/material_ui.dart';
import 'api.dart' as api;
import 'api.scope.dart';

// Decides whether guarded should even be mounted: a local_only
// (guest) identity should never make the deeppool calls that
// widget performs, so it's simplest to never create its state at all rather
// than guard each call inside it.
//
// Listens to the session's `changed` notifier rather than depending on
// SessionData (InheritedWidget) directly - it never notifies, the session is
// replaced in place. `changed.value = next` fires on every replacement, so it's
// the reliable signal to rebuild on here.
class LocalOnlyGuard extends StatelessWidget {
  final Widget child;
  final Widget Function(Widget) guarded;
  const LocalOnlyGuard(this.child, this.guarded, {super.key});

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<api.Session>(
      valueListenable: context.session.changed,
      builder: (context, session, _) {
        // a guest has the zero session, guarded would call the cloud with an empty session token.
        if (session.isZero) {
          return child;
        }
        return guarded(child);
      },
    );
  }
}
