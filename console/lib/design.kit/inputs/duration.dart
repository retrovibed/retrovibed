import 'dart:core';
import 'dart:core' as core;
import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import '../../design.kit/theme.defaults.dart';

// Unit choices and their Duration multipliers.
const _units = [
  (label: 'sec', duration: core.Duration(seconds: 1)),
  (label: 'min', duration: core.Duration(minutes: 1)),
  (label: 'hr', duration: core.Duration(hours: 1)),
];

// Duration shadows dart:core's Duration within this library, use core.Duration for the value type.
class Duration extends StatefulWidget {
  final core.Duration value;
  final ValueChanged<core.Duration> onChanged;
  final String tooltip;

  const Duration({
    super.key,
    required this.value,
    required this.onChanged,
    this.tooltip = '',
  });

  @override
  State<Duration> createState() => _DurationState(_DurationState._unitFor(this.value));
}

class _DurationState extends State<Duration> {
  ({String label, core.Duration duration}) _unit;

  _DurationState(this._unit);

  // Pick the largest unit that divides the duration evenly, defaulting to s.
  static ({String label, core.Duration duration}) _unitFor(core.Duration d) {
    if (d.inMinutes > 0 && d.inMinutes % 60 == 0) return _units[2]; // hr
    if (d.inSeconds > 0 && d.inSeconds % 60 == 0) return _units[1]; // m
    return _units[0]; // s
  }

  String _initialText() {
    final amount = widget.value.inSeconds ~/ _unit.duration.inSeconds;
    return amount > 0 ? amount.toString() : '';
  }

  void _emit(String text) {
    final n = int.tryParse(text);
    if (n == null || n <= 0) return;
    widget.onChanged(_unit.duration * n);
  }

  @override
  Widget build(BuildContext context) {
    final defaults = Defaults.of(context);

    return Tooltip(
      message: widget.tooltip,
      child: Row(
        mainAxisSize: MainAxisSize.min,
        spacing: defaults.spacing,
        children: [
          Flexible(
            child: TextFormField(
              key: ValueKey(_unit),
              initialValue: _initialText(),
              keyboardType: TextInputType.number,
              inputFormatters: [FilteringTextInputFormatter.digitsOnly],
              decoration: InputDecoration(isDense: true),
              onFieldSubmitted: _emit,
            ),
          ),
          // ink is painted on the nearest Material, which sits below the form container's
          // background; a transparent Material keeps the splash visible.
          Material(
            type: MaterialType.transparency,
            child: DropdownButton<({String label, core.Duration duration})>(
              value: _unit,
              underline: const SizedBox(),
              // the button's own InkWell sets the cursor, so it must be given here.
              mouseCursor: SystemMouseCursors.click,
              borderRadius: defaults.borderRadius,
              padding: EdgeInsets.symmetric(horizontal: defaults.spacing),
              onChanged: (unit) {
                if (unit == null) return;
                setState(() => _unit = unit);
              },
              items: _units.map((u) => DropdownMenuItem(value: u, child: Text(u.label))).toList(),
            ),
          ),
        ],
      ),
    );
  }
}
