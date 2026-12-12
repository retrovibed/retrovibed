import 'package:material_ui/material_ui.dart';
import 'package:protobuf/protobuf.dart';
import '../help.dart';
import '../theme.defaults.dart';

// dropdown form of Presets, selects the preset whose result matches current, otherwise 'custom'.
// matching hashes the values of current against each preset applied to a copy, so T's hashCode
// must be derived from its values, as it is for protobuf messages and plain values like int.
class Dropdown<T> extends StatelessWidget {
  static const int _custom = -1;

  final T current;
  final List<({String label, T Function(T current) apply})> presets;
  final ValueChanged<T> onSelected;
  final Widget help;
  final String tooltip;

  const Dropdown({
    super.key,
    required this.current,
    required this.presets,
    required this.onSelected,
    this.help = HelpScope.None,
    this.tooltip = '',
  });

  // protobuf presets mutate and return their argument, so they are applied to a copy.
  T _copy() {
    final Object? c = current;
    return c is GeneratedMessage ? c.deepCopy() as T : current;
  }

  // index of the first preset that yields the current value, _custom when none do.
  int _selected() {
    final hash = current.hashCode;
    for (var i = 0; i < presets.length; i++) {
      if (presets[i].apply(_copy()).hashCode == hash) return i;
    }
    return _custom;
  }

  @override
  Widget build(BuildContext context) {
    final selected = _selected();
    final defaults = Defaults.of(context);
    return Padding(
      padding: EdgeInsets.symmetric(horizontal: defaults.spacing),
      child: Help(
        Tooltip(
          message: tooltip,
          // ink is painted on the nearest Material, which sits below the form container's
          // background; a transparent Material keeps the splash visible.
          child: Material(
            type: MaterialType.transparency,
            child: DropdownButton<int>(
              value: selected,
              underline: const SizedBox(),
              // the button's own InkWell sets the cursor, so it must be given here.
              mouseCursor: SystemMouseCursors.click,
              borderRadius: defaults.borderRadius,
              // inside the InkWell, so the splash and hover cover the padding.
              padding: EdgeInsets.symmetric(horizontal: defaults.spacing),
              onChanged: (i) {
                // custom is a description of the current values, not something to apply.
                if (i == null || i == _custom) return;
                onSelected(presets[i].apply(_copy()));
              },
              items: [
                // custom is only listed while no preset matches, the value must exist in items.
                if (selected == _custom) const DropdownMenuItem(value: _custom, child: Text('custom')),
                for (var i = 0; i < presets.length; i++) DropdownMenuItem(value: i, child: Text(presets[i].label)),
              ],
            ),
          ),
        ),
        help,
      ),
    );
  }
}
