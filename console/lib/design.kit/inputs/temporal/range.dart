import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/inputs/temporal/instance.dart';
import 'package:retrovibed/design.kit/noop.dart' as noop;
import 'package:retrovibed/design.kit/theme.defaults.dart';
import 'package:retrovibed/timex.dart' as timex;

// a range of time, the begin and the end are each an Instance and share the layout.
class Range extends StatelessWidget {
  final timex.Range value;
  final ValueChanged<timex.Range> onChanged;
  // called with the current begin or end when either is pressed or gains focus.
  final ValueChanged<DateTime> onFocus;
  final String layout;
  // between the begin and the end.
  final double spacing;

  const Range({
    super.key,
    required this.value,
    this.onChanged = noop.fnNoop,
    this.onFocus = noop.fnNoop,
    this.layout = timex.Layout.datetime,
    this.spacing = Defaults.kSpacing / 2,
  });

  @override
  Widget build(BuildContext context) {
    return Row(
      spacing: spacing,
      children: [
        Expanded(
          child: Instance(
            value: value.begin,
            onChanged: (v) => onChanged(timex.Range(v, value.end)),
            onFocus: onFocus,
            layout: layout,
          ),
        ),
        Expanded(
          child: Instance(
            value: value.end,
            onChanged: (v) => onChanged(timex.Range(value.begin, v)),
            onFocus: onFocus,
            layout: layout,
          ),
        ),
      ],
    );
  }
}
