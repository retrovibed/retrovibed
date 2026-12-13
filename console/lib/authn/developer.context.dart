import 'package:material_ui/material_ui.dart';
import 'developer.mode.dart';
import 'development.scope.dart';

// the developer flags of the nearest DevelopmentScope. reading a flag makes the
// calling widget depend on it, writing one rebuilds every dependent. without a
// scope every flag reads false and writes are ignored.
class DeveloperFlags {
  final BuildContext context;
  const DeveloperFlags(this.context);

  DeveloperMode get _mode =>
      context.dependOnInheritedWidgetOfExactType<DevelopmentScopeData>()?.notifier?.value ?? DeveloperMode();

  void _update(DeveloperMode Function(DeveloperMode) change) {
    final notifier = context.getInheritedWidgetOfExactType<DevelopmentScopeData>()?.notifier;
    if (notifier == null) return;
    notifier.value = change(notifier.value);
  }

  bool get alpha => _mode.alpha;
  set alpha(bool v) => _update((m) => m.copyWith(alpha: v));

  bool get beta => _mode.beta;
  set beta(bool v) => _update((m) => m.copyWith(beta: v));

  bool get networking => _mode.networking;
  set networking(bool v) => _update((m) => m.copyWith(networking: v));

  bool get subscription => _mode.subscription;
  set subscription(bool v) => _update((m) => m.copyWith(subscription: v));

  bool get recommendations => _mode.recommendations;
  set recommendations(bool v) => _update((m) => m.copyWith(recommendations: v));

  bool get releases => _mode.releases;
  set releases(bool v) => _update((m) => m.copyWith(releases: v));

  bool get debug => _mode.debug;
  set debug(bool v) => _update((m) => m.copyWith(debug: v));
}

extension DeveloperContext on BuildContext {
  DeveloperFlags get developer => DeveloperFlags(this);
}
