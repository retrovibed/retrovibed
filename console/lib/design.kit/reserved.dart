import 'package:material_ui/material_ui.dart';

import 'container.dart' as ds show Container;

/// Adjusts [MediaQueryData.size] for [child] by subtracting horizontal and
/// vertical space specified in [padding] and [margin].
///
/// Use [Reserved] inside multi-pane or chrome-heavy layouts (such as sidebars,
/// navigation rails, toolbars, or inset panels) when descendants inspect
/// `MediaQuery.of(context).size` or `MediaQuery.sizeOf(context)` and should
/// see the remaining available viewport dimensions rather than the full screen
/// size.
///
/// Both [padding] and [margin] contribute their `horizontal` (`left + right`)
/// and `vertical` (`top + bottom`) extents to the subtracted width and height,
/// clamped at `0.0`. This widget only updates [MediaQueryData.size] for its
/// subtree; it does not apply visual padding or margins to [child] itself.
class Reserved extends StatelessWidget {
  const Reserved({
    super.key,
    required this.child,
    this.padding = EdgeInsets.zero,
    this.margin = EdgeInsets.zero,
  });

  final Widget child;
  final EdgeInsets padding;
  final EdgeInsets margin;

  @override
  Widget build(BuildContext context) {
    final data = MediaQuery.of(context);

    final removedWidth = padding.horizontal + margin.horizontal;
    final removedHeight = padding.vertical + margin.vertical;

    final nextSize = Size(
      (data.size.width - removedWidth).clamp(0.0, double.infinity),
      (data.size.height - removedHeight).clamp(0.0, double.infinity),
    );

    return ds.Container(
      padding: padding,
      margin: margin,
      MediaQuery(
        data: data.copyWith(size: nextSize),
        child: child,
      ),
    );
  }
}
