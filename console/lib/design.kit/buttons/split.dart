import 'package:material_ui/material_ui.dart';

import 'package:retrovibed/design.kit/theme.defaults.dart';

/// renders [ current | toggle ], current is the default action and the toggle opens a menu
/// containing the children. children should be [MenuItemButton]s so a press closes the menu.
/// without children only current is rendered.
///
/// the segments inherit the ambient [OutlinedButtonTheme] and the menu the ambient
/// [MenuTheme], so a [Theme] parent restyles them. only the joined geometry is owned here.
/// takes the width of its parent, and the menu is as wide as the split, directly beneath it.
class SplitButton extends StatefulWidget {
  static const Radius _radius = Radius.circular(20);

  final Widget current;
  final List<Widget> children;
  final Widget toggle;

  /// the gap between current and the toggle.
  final double spacing;

  const SplitButton({
    super.key,
    required this.current,
    this.children = const [],
    this.toggle = const Text("»"),
    this.spacing = 0,
  });

  @override
  State<SplitButton> createState() => _SplitButtonState();
}

class _SplitButtonState extends State<SplitButton> {
  final GlobalKey _row = GlobalKey();
  double _width = 0;

  @override
  Widget build(BuildContext context) {
    if (widget.children.isEmpty) return widget.current;

    final theme = Theme.of(context);
    final ambient = theme.outlinedButtonTheme.style;

    // the ambient corner radius, so a parent can square or round the split as a whole.
    final shape = ambient?.shape?.resolve(const {});
    final radius = switch (shape) {
      RoundedRectangleBorder(:final borderRadius) => borderRadius.resolve(Directionality.of(context)).topLeft,
      _ => SplitButton._radius,
    };

    // squares the joined edges of the segments. buttons default to the arrow cursor on desktop.
    OutlinedButtonThemeData joined(BorderRadius corners) => OutlinedButtonThemeData(
      style: (ambient ?? const ButtonStyle()).merge(
        OutlinedButton.styleFrom(shape: RoundedRectangleBorder(borderRadius: corners)).copyWith(
          mouseCursor: WidgetStatePropertyAll(SystemMouseCursors.click),
        ),
      ),
    );

    final end = joined(BorderRadius.horizontal(right: radius));

    // the menu panel shrinks to its widest item, so the items carry the split's width.
    // menu item buttons also default to the arrow cursor and desktop's compact density.
    final items = ButtonStyle(
      minimumSize: WidgetStatePropertyAll(Size(_width, kMinInteractiveDimension)),
    );
    final menu = (theme.menuButtonTheme.style ?? const ButtonStyle()).merge(items);

    // the toggle is stretched to the height of current, which the theme may size.
    return IntrinsicHeight(
      child: Row(
        mainAxisSize: MainAxisSize.max,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: widget.spacing,
        children: [
          Expanded(
            child: OutlinedButtonTheme(
              data: joined(BorderRadius.horizontal(left: radius)),
              child: widget.current,
            ),
          ),
          OutlinedButtonTheme(
            data: end,
            child: MenuAnchor(
              // the right edge of the menu is the split's, so it sits directly below it.
              style: MenuStyle(
                alignment: AlignmentDirectional.bottomEnd,
                fixedSize: WidgetStatePropertyAll(Size.fromWidth(_width)),
              ),
              alignmentOffset: Offset(-_width, 0),
              menuChildren: [
                for (final child in widget.children)
                  MenuButtonTheme(
                    data: MenuButtonThemeData(style: menu),
                    child: child,
                  ),
              ],
              builder: (context, controller, _) => OutlinedButton(
                // sized to the glyph, the default minimum width makes the toggle several times wider than it needs to be.
                style: OutlinedButton.styleFrom(
                  minimumSize: Size.zero,
                  padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                  tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                ).merge(end.style),
                onPressed: () {
                  if (controller.isOpen) return controller.close();
                  // the popup sizes itself to its content, so the width is only known once laid out.
                  final box = _row.currentContext?.findRenderObject() as RenderBox?;
                  setState(() => _width = box?.size.width ?? _width);
                  WidgetsBinding.instance.addPostFrameCallback((_) => controller.open());
                },
                // child: widget.toggle,
                child: Padding(
                  padding: EdgeInsets.symmetric(horizontal: 4),
                  child: widget.toggle,
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
