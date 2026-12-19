import 'dart:core' hide Duration;
import 'dart:core' as core show Duration;

import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/inputs/temporal/typography.dart' as typography;
import 'package:retrovibed/design.kit/noop.dart' as noop;

// a duration displayed in a button, pressing it swaps the button in place for boxes to edit it,
// Return accepts and Escape cancels. see typography.Duration.
class Duration extends StatelessWidget {
  final core.Duration value;
  final ValueChanged<core.Duration> onChanged;
  // called with the current value when the display is pressed or gains focus.
  final ValueChanged<core.Duration> onFocus;

  // a golang time layout of the parts displayed and edited, 02 days, 15 hours, 04 minutes, 05 seconds,
  // .000 fractions of a second and ± the sign. the largest part is the total and a part typed past what it
  // holds carries into the larger ones, 15:04:05 holds 90 minutes as 01:30:00.
  final String layout;

  const Duration({
    super.key,
    required this.value,
    this.onChanged = noop.fnNoop,
    this.onFocus = noop.fnNoop,
    this.layout = '15:04:05',
  });

  @override
  Widget build(BuildContext context) {
    return typography.Duration(value, layout: layout, onChanged: onChanged, onFocus: onFocus);
  }
}
