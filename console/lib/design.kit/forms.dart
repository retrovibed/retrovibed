export './forms/field.dart';
export './forms/container.dart';
export './forms/input.checkbox.dart';
export './forms/item.management.dart';
import 'package:material_ui/material_ui.dart';
import './help.dart' show HelpScope;
import './forms/presets.dart' as _buttons;
import './forms/presets.dropdown.dart' as _presets;

// namespace for the preset inputs, forms.presets.Buttons and forms.presets.Dropdown.
abstract class presets {
  static Widget Buttons<T>({
    Key? key,
    required T current,
    required List<({String label, T Function(T current) apply})> presets,
    required ValueChanged<T> onSelected,
    Widget help = HelpScope.None,
    String tooltip = '',
  }) => _buttons.Buttons<T>(
    key: key,
    current: current,
    presets: presets,
    onSelected: onSelected,
    help: help,
    tooltip: tooltip,
  );

  static Widget Dropdown<T>({
    Key? key,
    required T current,
    required List<({String label, T Function(T current) apply})> presets,
    required ValueChanged<T> onSelected,
    Widget help = HelpScope.None,
    String tooltip = '',
  }) => _presets.Dropdown<T>(
    key: key,
    current: current,
    presets: presets,
    onSelected: onSelected,
    help: help,
    tooltip: tooltip,
  );
}

typedef FnOnChange<T> = Future<T> Function(T v);

Future<T> FnOnChangeNoop<T>(T v) => Future.value(v);
