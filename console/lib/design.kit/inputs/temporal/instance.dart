import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/empty.dart' show Empty;
import 'package:retrovibed/design.kit/noop.dart' as noop;
import 'package:retrovibed/design.kit/inputs/temporal/typography.dart' as typography;
import 'package:retrovibed/timex.dart' as timex;

// a timestamp displayed in a button, pressing it swaps the button in place for a box per part to edit it
// in local time, Return accepts and Escape or leaving cancels, onChanged receives UTC. never and always
// are edited from the epoch. see typography.Instant.
class Instance extends StatelessWidget {
  final DateTime value;
  final ValueChanged<DateTime> onChanged;
  // called with the current value when the display is pressed or gains focus.
  final ValueChanged<DateTime> onFocus;

  // a golang time layout (2006/01/02 15:04:05.000) of the parts displayed and edited, see timex.Layout.
  // parts outside the layout keep the current value, a part that does not exist (Feb 30) is refused.
  // editing supports the numeric tokens: 2006 01 1 02 2 _2 15 03 3 04 4 05 5 PM pm .000 .000000
  // names (Jan, Monday) and the 2 digit year (06) can only be displayed.
  final String layout;

  // shown in place of the parts for timex.inf and timex.neginf.
  final Widget inf;
  final Widget ninf;

  const Instance({
    super.key,
    required this.value,
    this.onChanged = noop.fnNoop,
    this.onFocus = noop.fnNoop,
    this.layout = timex.Layout.datetime,
    this.inf = Empty,
    this.ninf = Empty,
  });

  // only the year, the rest of the value is kept.
  factory Instance.year({
    Key? key,
    required DateTime value,
    ValueChanged<DateTime> onChanged = noop.fnNoop,
    ValueChanged<DateTime> onFocus = noop.fnNoop,
  }) => Instance(key: key, value: value, onChanged: onChanged, onFocus: onFocus, layout: '2006');

  // only the month, the rest of the value is kept. a month the day does not fit (Feb 30) is refused.
  factory Instance.month({
    Key? key,
    required DateTime value,
    ValueChanged<DateTime> onChanged = noop.fnNoop,
    ValueChanged<DateTime> onFocus = noop.fnNoop,
  }) => Instance(key: key, value: value, onChanged: onChanged, onFocus: onFocus, layout: '01');

  @override
  Widget build(BuildContext context) {
    return typography.Instant(value, layout: layout, onChanged: onChanged, onFocus: onFocus, inf: inf, ninf: ninf);
  }
}
