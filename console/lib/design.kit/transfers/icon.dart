import 'package:material_ui/material_ui.dart';
import 'package:material_ui/material_ui.dart' as material show Icon;
import 'package:retrovibed/design.kit/empty.dart';
import 'package:retrovibed/design.kit/icon.dart' as _icons;

// circular progress displayed around a icon.
class Icon extends StatelessWidget {
  static const kDefault = const material.Icon(Icons.downloading);
  final String tooltip;
  final double percentage;
  final Widget help;
  final Widget icon;
  final double? size;
  final Duration ease;
  final Color background;
  final Color foreground;
  final double strokeWidth;
  final EdgeInsets padding;

  const Icon({
    super.key,
    this.tooltip = '',
    this.percentage = 0.0,
    this.help = Empty,
    this.icon = kDefault,
    this.size,
    this.ease = const Duration(milliseconds: 150),
    this.background = Colors.transparent,
    this.foreground = Colors.blue,
    this.strokeWidth = 1.0,
    this.padding = EdgeInsets.zero,
  });

  @override
  Widget build(BuildContext context) {
    return _icons.Icon(
      ease: ease,
      tooltip: tooltip,
      help: help,
      padding: padding,
      Stack(
        alignment: Alignment.center,
        children: [
          SizedBox.expand(
            child: CircularProgressIndicator(
              backgroundColor: background,
              strokeWidth: strokeWidth,
              color: foreground,
              value: percentage,
            ),
          ),
          icon,
        ],
      ),
    );
  }
}
