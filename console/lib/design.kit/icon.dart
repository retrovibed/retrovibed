import 'package:material_ui/material_ui.dart';
import 'help.dart';
import 'empty.dart';

class Icon extends StatelessWidget {
  final String tooltip;
  final double percentage;
  final Widget help;
  final Widget child;
  final double? size;
  final Duration ease;
  final EdgeInsets padding;

  static double autosize(BuildContext context) {
    final style = DefaultTextStyle.of(context).style;
    final fontSize = style.fontSize ?? Theme.of(context).textTheme.bodyMedium?.fontSize ?? 14.0;
    final lineHeight = fontSize * (style.height ?? 1.0);
    final autosized = lineHeight > 0 ? lineHeight : fontSize;
    // print("icon.autosize  ${lineHeight} | ${fontSize} | ${IconTheme.of(context).size} -> ${autosized}");
    return autosized;
  }

  const Icon(
    this.child, {
    super.key,
    this.tooltip = '',
    this.percentage = 0.0,
    this.help = Empty,
    this.size,
    this.ease = const Duration(milliseconds: 150),
    this.padding = EdgeInsets.zero,
  });

  @override
  Widget build(BuildContext context) {
    final _size = size ?? IconTheme.of(context).size;
    return AnimatedSize(
      duration: ease,
      child: Help(
        Tooltip(
          message: tooltip,
          child: Padding(
            padding: padding,
            child: SizedBox.square(
              dimension: _size,
              child: IconTheme.merge(
                data: IconThemeData(size: _size),
                child: child,
              ),
            ),
          ),
        ),
        help,
      ),
    );
  }
}
