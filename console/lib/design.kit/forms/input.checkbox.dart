import 'package:material_ui/material_ui.dart' as m;
import 'package:retrovibed/design.kit/theme.defaults.dart' as theming;
import '../help.dart';

class Checkbox extends m.StatelessWidget {
  final m.Widget? label;
  final m.Widget? description;
  final m.Widget? trailing;
  final m.Widget help;
  final String tooltip;
  final bool dense;
  final bool value;
  final m.Alignment alignment;
  final void Function(bool?)? onChanged;
  Checkbox(
    this.label, {
    super.key,
    this.onChanged,
    this.trailing,
    this.description,
    this.help = HelpScope.None,
    this.tooltip = "",
    this.value = false,
    this.dense = false,
    this.alignment = m.Alignment.center,
  });

  @override
  m.Widget build(m.BuildContext context) {
    final defaults = theming.Defaults.of(context);
    return Help(
      m.Tooltip(
        message: tooltip,
        child: m.Material(
          color: m.Colors.transparent,
          child: m.CheckboxListTile(
            dense: dense,
            title: label,
            secondary: trailing,
            subtitle: description,
            value: value,
            onChanged: onChanged,
            controlAffinity: m.ListTileControlAffinity.leading,
            visualDensity: m.VisualDensity.compact,
            materialTapTargetSize: m.MaterialTapTargetSize.shrinkWrap,
            contentPadding: m.EdgeInsets.zero,
            shape: m.RoundedRectangleBorder(borderRadius: defaults.borderRadius),
          ),
        ),
      ),
      help,
    );
  }
}
