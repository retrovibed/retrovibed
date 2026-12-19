import 'package:material_ui/material_ui.dart';
import '../theme.defaults.dart' as theming;

// const defaults for use in default parameters, callers use ds.errors.decorations.
abstract class Decoration {
  static const error = BoxDecoration(color: theming.Defaults.kDanger);
  static const info = BoxDecoration(color: theming.Defaults.kOpaque);
  static const transparent = BoxDecoration(color: Colors.transparent);
}

class Decorations {
  const Decorations();

  final BoxDecoration error = Decoration.error;
  final BoxDecoration info = Decoration.info;
  final BoxDecoration transparent = Decoration.transparent;
}
