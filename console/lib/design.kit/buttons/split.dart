import 'package:material_ui/material_ui.dart';

/// renders [ current | toggle ], current is the default action and the toggle opens a menu
/// containing the children. children should be [MenuItemButton]s so a press closes the menu.
/// without children only current is rendered.
///
/// the segments inherit the ambient [OutlinedButtonTheme] and the menu the ambient
/// [MenuTheme], so a [Theme] parent restyles them. only the joined geometry is owned here.
/// the call site sets the size of the split through [constraints], and the menu is as wide as
/// the split, directly beneath it.
class SplitButton extends StatelessWidget {
  static const Radius _radius = Radius.circular(20);

  final Widget current;
  final List<Widget> children;
  final Widget toggle;

  /// the gap between current and the toggle.
  final double spacing;

  /// the size of the split, the menu takes its width and the toggle is stretched to its height.
  /// the height must be bounded. defaults to the width of the parent and the minimum interactive
  /// height. when the width is unbounded the menu is sized to its content.
  final BoxConstraints? constraints;

  const SplitButton({
    super.key,
    required this.current,
    this.constraints,
    this.children = const [],
    this.toggle = const Text("»"),
    this.spacing = 0,
  });

  @override
  Widget build(BuildContext context) {
    if (children.isEmpty) return current;

    final size = constraints ?? const BoxConstraints.tightFor(height: kMinInteractiveDimension);
    assert(size.hasBoundedHeight, "split button constraints must have a bounded height, the toggle is stretched to it");

    // the menu's width, which is unknown when the split's is unbounded.
    final double? width = size.hasBoundedWidth ? size.maxWidth : null;

    final theme = Theme.of(context);
    final ambient = theme.outlinedButtonTheme.style;

    // the ambient corner radius, so a parent can square or round the split as a whole.
    final shape = ambient?.shape?.resolve(const {});
    final radius = switch (shape) {
      RoundedRectangleBorder(:final borderRadius) => borderRadius.resolve(Directionality.of(context)).topLeft,
      _ => _radius,
    };

    // squares the joined edges of the segments. buttons default to the arrow cursor on desktop.
    // the ambient shape is replaced, merging would keep its rounded corners at the joint.
    OutlinedButtonThemeData joined(BorderRadius corners) => OutlinedButtonThemeData(
      style: (ambient ?? const ButtonStyle())
          .copyWith(shape: WidgetStatePropertyAll(RoundedRectangleBorder(borderRadius: corners)))
          .merge(ButtonStyle(mouseCursor: WidgetStatePropertyAll(SystemMouseCursors.click))),
    );

    // the toggle is drawn over current's edge so the joint is a single line.
    final overlap = Directionality.of(context) == TextDirection.ltr ? -1.0 : 1.0;

    final end = joined(BorderRadius.horizontal(right: radius));

    // the menu panel shrinks to its widest item, so the items carry the split's width.
    // menu item buttons also default to the arrow cursor and desktop's compact density.
    final items = ButtonStyle(
      minimumSize: WidgetStatePropertyAll(Size(width ?? 0, kMinInteractiveDimension)),
    );
    final menu = (theme.menuButtonTheme.style ?? const ButtonStyle()).merge(items);

    // the toggle is stretched to the height of the split.
    return ConstrainedBox(
      constraints: size,
      child: Row(
        mainAxisSize: MainAxisSize.max,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: spacing,
        children: [
          Expanded(
            child: OutlinedButtonTheme(
              data: joined(BorderRadius.horizontal(left: radius)),
              child: current,
            ),
          ),
          Transform.translate(
            offset: Offset(spacing == 0 ? overlap : 0, 0),
            child: OutlinedButtonTheme(
              data: end,
              child: MenuAnchor(
                // the right edge of the menu is the split's, so it sits directly below it.
                style: MenuStyle(
                  alignment: AlignmentDirectional.bottomEnd,
                  fixedSize: width == null ? null : WidgetStatePropertyAll(Size.fromWidth(width)),
                ),
                alignmentOffset: Offset(-(width ?? 0), 0),
                menuChildren: [
                  for (final child in children)
                    MenuButtonTheme(
                      data: MenuButtonThemeData(style: menu),
                      // pinned to the split's width so the item's edges are the split's, not its content's.
                      child: SizedBox(width: width, child: child),
                    ),
                ],
                builder: (context, controller, _) => OutlinedButton(
                  // sized to the glyph, the default minimum width makes the toggle several times wider than it needs to be.
                  style: OutlinedButton.styleFrom(
                    minimumSize: Size.zero,
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                    tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                  ).merge(end.style),
                  onPressed: () => controller.isOpen ? controller.close() : controller.open(),
                  // child: widget.toggle,
                  child: Padding(
                    padding: EdgeInsets.symmetric(horizontal: 4),
                    child: toggle,
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
