import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:retrovibed/design.kit/buttons.dart' show buttons;
import 'package:retrovibed/design.kit/empty.dart' as empty;
import 'package:retrovibed/design.kit/errors.dart' as errors;
import 'package:retrovibed/design.kit/noop.dart' as noop;
import 'package:retrovibed/design.kit/stateful.dart';
import 'package:retrovibed/design.kit/theme.defaults.dart';
import 'package:retrovibed/design.kit/typography/timestamp.dart' as typography;
import 'package:retrovibed/design.kit/debug.dart';
import 'package:retrovibed/timex.dart' as timex;

// a timestamp displayed with typography.Timestamp in a split button, the chevron opens
// a menu of hinted boxes to edit it in local time, onChanged receives UTC.
class TemporalInstance extends StatelessWidget {
  final DateTime value;
  final ValueChanged<DateTime> onChanged;
  // called with the current value when the display gains focus.
  final ValueChanged<DateTime> onFocus;

  // each part is edited unless it is empty.Empty (granularity).
  // hidden parts keep the current value, the sub-second ones become zero.
  static const Widget enabled = SizedBox();
  final Widget year;
  final Widget month;
  final Widget day;
  final Widget hour;
  final Widget minute;
  final Widget second;
  final Widget millisecond;
  final Widget microsecond;

  const TemporalInstance({
    super.key,
    required this.value,
    this.onChanged = noop.fnNoop,
    this.onFocus = noop.fnNoop,
    this.year = enabled,
    this.month = enabled,
    this.day = enabled,
    this.hour = enabled,
    this.minute = enabled,
    this.second = enabled,
    this.millisecond = enabled,
    this.microsecond = enabled,
  });

  // unparsable input falls back to neginf.
  factory TemporalInstance.iso8601(
    String ts, {
    Key? key,
    ValueChanged<DateTime> onChanged = noop.fnNoop,
    ValueChanged<DateTime> onFocus = noop.fnNoop,
  }) => TemporalInstance(
    key: key,
    value: ts.isEmpty ? timex.neginf : DateTime.tryParse(ts)?.toUtc() ?? timex.neginf,
    onChanged: onChanged,
    onFocus: onFocus,
  );

  @override
  Widget build(BuildContext context) {
    return buttons.Split(
      current: OutlinedButton(
        onPressed: () => onFocus(value),
        onFocusChange: (focused) {
          if (focused) onFocus(value);
        },
        child: typography.Timestamp(value),
      ),
      children: [_Editor(this)],
    );
  }
}

// the contents of the menu, built when it opens so the draft always starts from the current value.
class _Editor extends StatefulWidget {
  final TemporalInstance spec;

  const _Editor(this.spec);

  @override
  State<_Editor> createState() => _EditorState();
}

class _EditorState extends State<_Editor> with Stateful<_Editor>, LoadingState<_Editor> {
  // the raw edited parts, kept unnormalized (month 13 stays 13) until Return validates them.
  _Draft _draft = _Draft(timex.neginf);

  @override
  void initState() {
    super.initState();
    _draft.dispose();
    _draft = _Draft(widget.spec.value)..addListener(_edited);
  }

  @override
  void dispose() {
    _draft.dispose();
    super.dispose();
  }

  // editing dismisses a previous parse error.
  void _edited() {
    if (cause != errors.Cause.zero) cause = errors.Cause.zero;
  }

  Widget _box(
    String hint,
    int max,
    ValueNotifier<int> value, {
    required BoxConstraints constraints,
    bool autofocus = false,
  }) {
    return ConstrainedBox(
      constraints: constraints,
      child: _Part(value, hint, max, autofocus: autofocus, onSubmitted: _commit),
    );
  }

  // DateTime normalizes overflow (month 13, Feb 30, a DST gap), accept only values that round-trip.
  // hidden parts keep the value they were loaded with, the sub-second ones become zero.
  DateTime? _parse() {
    final d = _draft;
    final spec = widget.spec;
    final ts = DateTime(
      d.year.value,
      d.month.value,
      d.day.value,
      d.hour.value,
      d.minute.value,
      d.second.value,
      spec.millisecond != empty.Empty ? d.millisecond.value : 0,
      spec.microsecond != empty.Empty ? d.microsecond.value : 0,
    );
    final valid =
        ts.year == d.year.value &&
        ts.month == d.month.value &&
        ts.day == d.day.value &&
        ts.hour == d.hour.value &&
        ts.minute == d.minute.value &&
        ts.second == d.second.value &&
        (spec.millisecond == empty.Empty || ts.millisecond == d.millisecond.value) &&
        (spec.microsecond == empty.Empty || ts.microsecond == d.microsecond.value);
    return valid ? ts.toUtc() : null;
  }

  void _commit() {
    final ts = _parse();
    if (ts == null) return setState(() => cause = errors.errors.cause.text('not a valid timestamp', onTap: () => this.cause = errors.Cause.zero));
    widget.spec.onChanged(ts);
    MenuController.maybeOf(context)?.close();
  }

  @override
  Widget build(BuildContext context) {
    final defaults = Defaults.of(context);
    final spec = widget.spec;

    return FocusTraversalGroup(
      child: errors.Boundary(
        cause: cause,
        Padding(
          padding: EdgeInsets.all(defaults.spacing),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Debug.pink(
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    empty.Empty.maybe(
                      spec.year,
                      _box('year', 4, _draft.year, constraints: const BoxConstraints(maxWidth: 48), autofocus: true),
                    ),
                    empty.Empty.maybe(spec.month, const Text("/")),
                    empty.Empty.maybe(
                      spec.month,
                      _box('month', 2, _draft.month, constraints: const BoxConstraints(maxWidth: 24)),
                    ),
                    empty.Empty.maybe(spec.day, const Text("/")),
                    empty.Empty.maybe(
                      spec.day,
                      _box('day', 2, _draft.day, constraints: const BoxConstraints(maxWidth: 24)),
                    ),
                    empty.Empty.maybe(spec.hour, const Text(":")),
                    empty.Empty.maybe(
                      spec.hour,
                      _box('hour', 2, _draft.hour, constraints: const BoxConstraints(maxWidth: 24)),
                    ),
                    empty.Empty.maybe(spec.minute, const Text(":")),
                    empty.Empty.maybe(
                      spec.minute,
                      _box('min', 2, _draft.minute, constraints: const BoxConstraints(maxWidth: 24)),
                    ),
                    empty.Empty.maybe(spec.second, const Text(":")),
                    empty.Empty.maybe(
                      spec.second,
                      _box('sec', 2, _draft.second, constraints: const BoxConstraints(maxWidth: 24)),
                    ),
                    empty.Empty.maybe(spec.millisecond, const Text(".")),
                    empty.Empty.maybe(
                      spec.millisecond,
                      _box('ms', 3, _draft.millisecond, constraints: const BoxConstraints(maxWidth: 36)),
                    ),
                    empty.Empty.maybe(
                      spec.microsecond,
                      _box('µs', 3, _draft.microsecond, constraints: const BoxConstraints(maxWidth: 36)),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

// a hinted, digits only box for one part, a blank box is zero.
class _Part extends StatelessWidget {
  final ValueNotifier<int> value;
  final String hint;
  // the most digits the box accepts.
  final int max;
  final bool autofocus;
  final VoidCallback onSubmitted;

  const _Part(
    this.value,
    this.hint,
    this.max, {
    required this.autofocus,
    required this.onSubmitted,
  });

  @override
  Widget build(BuildContext context) {
    return TextFormField(
      maxLines: 1,
      maxLength: max,
      textAlign: TextAlign.center,
      initialValue: value.value.toString().padLeft(max, '0'),
      autofocus: autofocus,
      keyboardType: TextInputType.number,
      inputFormatters: [FilteringTextInputFormatter.digitsOnly],
      decoration: InputDecoration(isDense: true, counterText: '', hintText: hint),
      onChanged: (s) => value.value = int.tryParse(s) ?? 0,
      onFieldSubmitted: (_) => onSubmitted(),
    );
  }
}

// the raw parts of a timestamp, kept unnormalized until validated.
class _Draft {
  final ValueNotifier<int> year;
  final ValueNotifier<int> month;
  final ValueNotifier<int> day;
  final ValueNotifier<int> hour;
  final ValueNotifier<int> minute;
  final ValueNotifier<int> second;
  final ValueNotifier<int> millisecond;
  final ValueNotifier<int> microsecond;

  // the local time of ts, the neginf/inf sentinels start from the epoch.
  _Draft(DateTime ts) : this._local((ts == timex.neginf || ts == timex.inf ? timex.epoch : ts).toLocal());

  _Draft._local(DateTime ts)
    : year = ValueNotifier(ts.year),
      month = ValueNotifier(ts.month),
      day = ValueNotifier(ts.day),
      hour = ValueNotifier(ts.hour),
      minute = ValueNotifier(ts.minute),
      second = ValueNotifier(ts.second),
      millisecond = ValueNotifier(ts.millisecond),
      microsecond = ValueNotifier(ts.microsecond);

  // called when any part changes.
  void addListener(VoidCallback listener) {
    Listenable.merge([year, month, day, hour, minute, second, millisecond, microsecond]).addListener(listener);
  }

  void dispose() {
    year.dispose();
    month.dispose();
    day.dispose();
    hour.dispose();
    minute.dispose();
    second.dispose();
    millisecond.dispose();
    microsecond.dispose();
  }
}
