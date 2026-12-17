// ignore_for_file: non_constant_identifier_names
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/empty.dart';
import './transfers/icon.dart' as w1;

const transfers = TransfersNamespace(0);

double _percentage(double num, double denom) {
  return denom == 0 || denom.isNaN || denom.isInfinite ? 0.0 : (num / denom).clamp(0.0, 1.0);
}

extension type const TransfersNamespace(int _) {
  double percentage(double num, double denom) => _percentage(num, denom);
  IconNamespace get Icon => const IconNamespace(0);
}

extension type const IconNamespace(int _) {
  Widget call({
    Key? key,
    String tooltip = '',
    double percentage = 0.0,
    Widget help = Empty,
    Widget? icon,
    EdgeInsets padding = EdgeInsets.zero,
  }) {
    return w1.Icon(
      key: key,
      tooltip: tooltip,
      percentage: percentage,
      help: help,
      icon: icon ?? w1.Icon.kDefault,
      padding: padding,
    );
  }

  Widget watch<T>(
    ValueNotifier<T> listenable,
    double? Function(T) from, {
    Key? key,
    String tooltip = '',
    Widget help = Empty,
    Widget? icon,
    EdgeInsets padding = EdgeInsets.zero,
  }) {
    return ValueListenableBuilder<T>(
      valueListenable: listenable,
      builder: (context, current, _) {
        final percentage = from(current);
        if (percentage == null) return const SizedBox.shrink();

        return w1.Icon(
          key: key,
          tooltip: tooltip,
          percentage: percentage,
          help: help,
          icon: icon ?? w1.Icon.kDefault,
          padding: padding,
        );
      },
    );
  }

  Widget calc(
    double received,
    double total, {
    Key? key,
    String tooltip = '',
    Widget help = Empty,
    Widget? icon,
    EdgeInsets padding = EdgeInsets.zero,
  }) {
    return w1.Icon(
      percentage: _percentage(received, total),
      key: key,
      tooltip: tooltip,
      help: help,
      icon: icon ?? w1.Icon.kDefault,
      padding: padding,
    );
  }
}
