import 'package:material_ui/material_ui.dart';
import './errors/stateful.dart';

export './errors/stateful.dart';

mixin LoadingState<T extends StatefulWidget> on State<T>, Stateful<T> {
  bool loading = true;

  @override
  void setState(VoidCallback fn) {
    if (!mounted) return;
    super.setState(fn);
  }
}
