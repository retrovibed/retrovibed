import 'package:material_ui/material_ui.dart';
import 'package:material_ui/material_ui.dart' as material show Icon;
import 'package:retrovibed/design.kit/help.dart';
import 'package:retrovibed/design.kit/empty.dart';

// circular progress displayed around a icon.
class Icon extends StatelessWidget {
  static const kDefault = const material.Icon(Icons.downloading);
  final String tooltip;
  final double percentage;
  final Widget help;
  final Widget icon;
  final double? size;
  final Duration ease;
  final EdgeInsets padding;
  final Color background;
  final Color foreground;
  final double strokeWidth;

  const Icon({
    super.key,
    this.tooltip = '',
    this.percentage = 0.0,
    this.help = Empty,
    this.icon = kDefault,
    this.size,
    this.ease = const Duration(milliseconds: 150),
    this.padding = const EdgeInsets.all(8.0),
    this.background = Colors.transparent,
    this.foreground = Colors.blue,
    this.strokeWidth = 1.0,
  });

  @override
  Widget build(BuildContext context) {
    final _size = size ?? IconTheme.of(context).size ?? 24.0;
    return AnimatedSize(
      duration: ease,
      child: Help(
        Tooltip(
          message: tooltip,
          child: SizedBox.square(
            dimension: _size,
            child: Stack(
              alignment: Alignment.center,
              children: [
                SizedBox.expand(
                  child: CircularProgressIndicator(
                    backgroundColor: background,
                    strokeWidth: strokeWidth,
                    color: foreground,
                    // indeterminate until the sizes are known.
                    value: percentage,
                  ),
                ),
                icon,
              ],
            ),
          ),
        ),
        help,
      ),
    );
  }
}
