import 'dart:io';
import 'package:flutter/foundation.dart' as foundation;
import 'package:material_ui/material_ui.dart';
import 'developer.mode.dart';

// DevelopmentScope owns the developer flags for its subtree. read and write them
// with context.developer.
class DevelopmentScope extends StatefulWidget {
  final Widget child;

  const DevelopmentScope(this.child, {super.key});

  // the flags a new scope starts with.
  static DeveloperMode defaults() => DeveloperMode(
    debug: foundation.kDebugMode,
    alpha: foundation.kDebugMode,
    recommendations: true,
    releases: true,
    subscription: !(Platform.isAndroid || Platform.isIOS),
  );

  @override
  State<DevelopmentScope> createState() => _DevelopmentScopeState();
}

class _DevelopmentScopeState extends State<DevelopmentScope> {
  final ValueNotifier<DeveloperMode> flags = ValueNotifier(DevelopmentScope.defaults());

  @override
  void dispose() {
    flags.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return DevelopmentScopeData(notifier: flags, child: widget.child);
  }
}

// publishes the flags to the subtree, dependents rebuild when they change.
class DevelopmentScopeData extends InheritedNotifier<ValueNotifier<DeveloperMode>> {
  const DevelopmentScopeData({super.key, required super.notifier, required super.child});
}
