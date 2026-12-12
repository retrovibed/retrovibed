import 'package:material_ui/material_ui.dart';
import '../help.dart';
import '../theme.defaults.dart';

class Buttons<T> extends StatelessWidget {
  final T current;
  final List<({String label, T Function(T current) apply})> presets;
  final ValueChanged<T> onSelected;
  final Widget help;
  final String tooltip;

  const Buttons({
    super.key,
    required this.current,
    required this.presets,
    required this.onSelected,
    this.help = HelpScope.None,
    this.tooltip = '',
  });

  @override
  Widget build(BuildContext context) {
    final defaults = Defaults.of(context);
    return Help(
      Tooltip(
        message: tooltip,
        // ink is painted on the nearest Material, which sits below the form container's
        // background; a transparent Material keeps the splash visible.
        child: Material(
          type: MaterialType.transparency,
          child: Wrap(
            spacing: defaults.spacing,
            runSpacing: defaults.spacing,
            alignment: WrapAlignment.start,
            children: presets
                .map(
                  (p) => OutlinedButton(
                    onPressed: () => onSelected(p.apply(current)),
                    style: OutlinedButton.styleFrom(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 16,
                        vertical: 8,
                      ),
                      shape: RoundedRectangleBorder(
                        borderRadius: BorderRadius.circular(8),
                      ),
                    ),
                    child: Text(p.label),
                  ),
                )
                .toList(),
          ),
        ),
      ),
      help,
    );
  }
}
