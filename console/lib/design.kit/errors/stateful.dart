import 'package:material_ui/material_ui.dart';
import 'cause.dart';

// the cause shown by the state's own errors.Boundary, set it to Cause.zero to clear it.
mixin Stateful<X extends StatefulWidget> on State<X> {
  Widget _cause = Cause.zero;

  Widget get cause => _cause;

  set cause(Widget v) {
    if (!mounted) return;
    setState(() => _cause = v);
  }
}
