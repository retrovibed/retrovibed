import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/noop.dart' as noop;
import 'package:retrovibed/design.kit/inputs/temporal/typography.dart' as typography;
import 'package:retrovibed/timex.dart' as timex;

// a timestamp displayed in a button, pressing it swaps the button in place for hinted boxes to edit it
// in local time, Return accepts and Escape cancels, onChanged receives UTC. see typography.Timestamp.
class Instance extends StatelessWidget {
  final DateTime value;
  final ValueChanged<DateTime> onChanged;
  // called with the current value when the display is pressed or gains focus.
  final ValueChanged<DateTime> onFocus;

  // a golang time layout (2006/01/02 15:04:05.000) of the parts displayed and edited, see timex.Layout.
  // parts outside the layout keep the current value, the sub-second ones become zero.
  // editing supports the numeric tokens: 2006 01 1 02 2 _2 15 03 3 04 4 05 5 PM pm .000 .000000
  final String layout;

  const Instance({
    super.key,
    required this.value,
    this.onChanged = noop.fnNoop,
    this.onFocus = noop.fnNoop,
    this.layout = timex.Layout.datetime,
  });

  // unparsable input falls back to neginf.
  factory Instance.iso8601(
    String ts, {
    Key? key,
    ValueChanged<DateTime> onChanged = noop.fnNoop,
    ValueChanged<DateTime> onFocus = noop.fnNoop,
    String layout = timex.Layout.datetime,
  }) => Instance(
    key: key,
    value: ts.isEmpty ? timex.neginf : DateTime.tryParse(ts)?.toUtc() ?? timex.neginf,
    onChanged: onChanged,
    onFocus: onFocus,
    layout: layout,
  );

  @override
  Widget build(BuildContext context) {
    return typography.Instant(value, layout: layout, onChanged: onChanged, onFocus: onFocus);
  }
}
