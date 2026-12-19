import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/empty.dart' show Empty;
import 'package:retrovibed/design.kit/inputs/temporal/calendar.dart';
import 'package:retrovibed/design.kit/noop.dart' as noop;
import 'package:retrovibed/design.kit/theme.defaults.dart';
import 'package:retrovibed/timex.dart' as timex;

// a range of time, the begin and the end are each a Calendar and share the layout and limits.
class RangeCalendar extends StatelessWidget {
  final timex.Range value;
  final ValueChanged<timex.Range> onChanged;
  // called with the current begin or end when either is pressed or gains focus.
  final ValueChanged<DateTime> onFocus;
  // the days the calendars offer, typing is not limited by them.
  final DateTime? firstDate;
  final DateTime? lastDate;
  // see Instance.layout.
  final String layout;
  // between the begin and the end.
  final double spacing;
  // see Instance.inf and Instance.ninf, shown by both the begin and the end.
  final Widget inf;
  final Widget ninf;

  const RangeCalendar({
    super.key,
    required this.value,
    this.onChanged = noop.fnNoop,
    this.onFocus = noop.fnNoop,
    this.firstDate,
    this.lastDate,
    this.layout = timex.Layout.date,
    this.spacing = Defaults.kSpacing,
    this.inf = Empty,
    this.ninf = Empty,
  });

  @override
  Widget build(BuildContext context) {
    return Row(
      spacing: spacing,
      children: [
        Expanded(
          child: Calendar(
            value: value.begin,
            onChanged: (v) => onChanged(timex.Range(v, value.end)),
            onFocus: onFocus,
            firstDate: firstDate,
            lastDate: lastDate,
            layout: layout,
            inf: inf,
            ninf: ninf,
          ),
        ),
        Expanded(
          child: Calendar(
            value: value.end,
            onChanged: (v) => onChanged(timex.Range(value.begin, v)),
            onFocus: onFocus,
            firstDate: firstDate,
            lastDate: lastDate,
            layout: layout,
            inf: inf,
            ninf: ninf,
          ),
        ),
      ],
    );
  }
}
