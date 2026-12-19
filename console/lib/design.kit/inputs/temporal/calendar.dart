import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/buttons/split.dart';
import 'package:retrovibed/design.kit/empty.dart' show Empty;
import 'package:retrovibed/design.kit/inputs/temporal/instance.dart';
import 'package:retrovibed/design.kit/noop.dart' as noop;
import 'package:retrovibed/timex.dart' as timex;

// an Instance with a toggle that opens a calendar to pick the day, as a split button. the time of day is kept.
class Calendar extends StatelessWidget {
  // the width and height of the calendar in the menu.
  static const double _width = 330;
  static const double _height = 380;

  final DateTime value;
  final ValueChanged<DateTime> onChanged;
  // called with the current value when the display is pressed or gains focus.
  final ValueChanged<DateTime> onFocus;
  // the days the calendar offers, typing is not limited by them.
  final DateTime? firstDate;
  final DateTime? lastDate;
  // see Instance.layout.
  final String layout;
  // see Instance.inf and Instance.ninf.
  final Widget inf;
  final Widget ninf;

  const Calendar({
    super.key,
    required this.value,
    this.onChanged = noop.fnNoop,
    this.onFocus = noop.fnNoop,
    this.firstDate,
    this.lastDate,
    this.layout = timex.Layout.date,
    this.inf = Empty,
    this.ninf = Empty,
  });

  // the picked day with the time of day of the current value.
  void _pick(DateTime picked) {
    final current = value.toLocal();
    onChanged(
      DateTime(
        picked.year,
        picked.month,
        picked.day,
        current.hour,
        current.minute,
        current.second,
        current.millisecond,
        current.microsecond,
      ).toUtc(),
    );
  }

  @override
  Widget build(BuildContext context) {
    final first = (firstDate ?? timex.epoch).toLocal();
    final last = (lastDate ?? timex.inf).toLocal();
    final current = value.toLocal();
    // never and always are outside of the days the calendar offers, open on today instead of the edge
    // which only has the one selectable day.
    final inside = !current.isBefore(first) && !current.isAfter(last);
    final now = DateTime.now();
    final initial = inside ? current : (now.isBefore(first) ? first : (now.isAfter(last) ? last : now));

    return SplitButton(
      current: Instance(value: value, onChanged: onChanged, onFocus: onFocus, layout: layout, inf: inf, ninf: ninf),
      toggle: const Icon(Icons.calendar_today),
      children: [
        // the menu is as wide as the split, the calendar sits under the toggle.
        Builder(
          builder: (context) => Align(
            alignment: AlignmentDirectional.centerEnd,
            child: SizedBox(
              width: _width,
              height: _height,
              // the menu scrolls with the primary controller, the calendar's own scrolling must not share it.
              child: PrimaryScrollController.none(
                child: CalendarDatePicker(
                  initialDate: initial,
                  firstDate: first,
                  lastDate: last,
                  onDateChanged: (d) {
                    MenuController.maybeOf(context)?.close();
                    _pick(d);
                  },
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }
}
