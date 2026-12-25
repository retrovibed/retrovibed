import 'package:material_ui/material_ui.dart';
import 'empty.dart';
import 'errors/boundary.dart' as b;
import 'errors/causes.dart';
import 'errors/decorations.dart';
import 'errors/http.dart';
import 'errors/network.dart';

export 'errors/boundary.dart';
export 'errors/causes.dart';
export 'errors/decorations.dart' show Decorations;
export 'errors/cause.dart';
export 'errors/http.dart';
export 'errors/maybe.dart';
export 'errors/network.dart';
export 'errors/stateful.dart';

class _Namespace {
  const _Namespace();

  final Causes cause = const Causes();
  final Decorations decorations = const Decorations();
  final HttpErrors http = const HttpErrors();
  final NetworkErrors network = const NetworkErrors();

  Widget Boundary(
    Widget child, {
    Key? key,
    Widget cause = Empty,
    BorderRadius borderRadius = BorderRadius.zero,
    List<BoxShadow> tint = const [],
    AlignmentGeometry alignment = Alignment.center,
    Clip clipBehavior = Clip.antiAlias,
  }) {
    return b.Boundary(
      child,
      key: key,
      cause: cause,
      borderRadius: borderRadius,
      tint: tint,
      alignment: alignment,
      clipBehavior: clipBehavior,
    );
  }
}

const _Namespace errors = _Namespace();
