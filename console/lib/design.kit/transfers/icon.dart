import 'package:material_ui/material_ui.dart';
import 'package:material_ui/material_ui.dart' as material show Icon;
import 'package:retrovibed/design.kit/help.dart';
import 'package:retrovibed/design.kit/empty.dart';

// circular progress displayed around a icon.
class Icon extends StatelessWidget {
  final String tooltip;
  final double percentage;
  final Widget help;
  final IconData icon;
  final double? size;
  final Duration ease;
  final EdgeInsets padding;

  const Icon({
    super.key,
    this.tooltip = '',
    this.percentage = 0.0,
    this.help = Empty,
    this.icon = Icons.downloading,
    this.size,
    this.ease = const Duration(milliseconds: 150),
    this.padding = const EdgeInsets.all(8.0),
  });

  // factory Icon.calc(
  //   double received,
  //   double total, {
  //   Key? key,
  //   String tooltip = '',
  //   Widget help = Empty,
  //   IconData icon = Icons.downloading,
  //   Duration ease = const Duration(milliseconds: 150),
  //   double? size,
  // }) {
  //   return Icon(
  //     percentage: total == 0 ? 0.0 : (received / total).clamp(0.0, 1.0),
  //     key: key,
  //     tooltip: tooltip,
  //     help: help,
  //     icon: icon,
  //     size: size,
  //     ease: ease,
  //   );
  // }

  // static Widget watch<T>(
  //   ValueNotifier<T> listenable,
  //   double Function(T) calc, {
  //   Key? key,
  //   String tooltip = '',
  //   Widget help = Empty,
  //   IconData icon = Icons.downloading,
  //   Duration ease = const Duration(milliseconds: 150),
  //   double? size,
  // }) {
  //   return ValueListenableBuilder<T>(
  //     valueListenable: listenable,
  //     builder: (context, current, _) => Icon(
  //       key: key,
  //       tooltip: tooltip,
  //       help: help,
  //       icon: icon,
  //       size: size,
  //       ease: ease,
  //       percentage: calc(current),
  //     ),
  //   );
  // }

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
                    strokeWidth: 2.0,
                    // indeterminate until the sizes are known.
                    value: percentage,
                  ),
                ),
                material.Icon(icon, size: _size / 2),
              ],
            ),
          ),
        ),
        help,
      ),
    );
  }
}
