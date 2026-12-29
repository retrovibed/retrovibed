// ignore_for_file: non_constant_identifier_names
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/empty.dart';
import 'package:retrovibed/design.kit/help.scope.dart' show HelpScope;
import 'package:retrovibed/design.kit/errors/cause.dart' show Cause;
import './transfers/icon.dart' as w1;
import './transfers/row.dart' as w2;
import 'package:retrovibed/media/api.dart' as api;
import './transfers/button.dart' as w3;

const transfers = TransfersNamespace(0);

double _percentage(double num, double denom) {
  return denom == 0 || denom.isNaN || denom.isInfinite ? 0.0 : (num / denom).clamp(0.0, 1.0);
}

extension type const TransfersNamespace(int _) {
  double percentage(double num, double denom) => _percentage(num, denom);
  IconNamespace get Icon => const IconNamespace(0);
  RowNamespace get Row => const RowNamespace(0);
  ButtonNamespace get Button => const ButtonNamespace(0);
}

extension type const ButtonNamespace(int _) {
  Widget call({
    Key? key,
    required Future<api.Download> Function() onPressed,
    required double Function(api.Download) percentage,
    String tooltip = '',
    Widget help = HelpScope.None,
    Widget icon = const Icon(Icons.download),
    double iconSize = 24.0,
    bool disabled = false,
  }) {
    return w3.Button(
      key: key,
      onPressed: onPressed,
      percentage: percentage,
      tooltip: tooltip,
      help: help,
      icon: icon,
      iconSize: iconSize,
      disabled: disabled,
    );
  }
}

extension type const RowNamespace(int _) {
  Widget call({
    Key? key,
    required String name,
    double? percentage = 0.0,
    int rate = 0,
    int? peers,
    List<Widget> trailing = const [],
    Widget help = HelpScope.None,
    Widget cause = Cause.zero,
  }) {
    return w2.Row(
      key: key,
      name: name,
      percentage: percentage,
      rate: rate,
      peers: peers,
      trailing: trailing,
      help: help,
      cause: cause,
    );
  }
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
