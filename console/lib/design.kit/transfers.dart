// ignore_for_file: non_constant_identifier_names
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/empty.dart';
import './transfers/icon.dart' as w1;

const transfers = TransfersNamespace(0);

extension type const TransfersNamespace(int _) {
  IconNamespace get Icon => const IconNamespace(0);
}

extension type const IconNamespace(int _) {
  Widget watch<T>(
    ValueNotifier<T> listenable,
    double? Function(T) from, {
    Key? key,
    String tooltip = '',
    Widget help = Empty,
    IconData icon = Icons.downloading,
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
          icon: icon,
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
    IconData icon = Icons.downloading,
  }) {
    return w1.Icon(
      percentage: total == 0 || total.isNaN || total.isInfinite ? 0.0 : (received / total).clamp(0.0, 1.0),
      key: key,
      tooltip: tooltip,
      help: help,
      icon: icon,
    );
  }
}
