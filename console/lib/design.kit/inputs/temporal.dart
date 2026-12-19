// ignore_for_file: non_constant_identifier_names
import 'temporal/calendar.dart' as calendar;
import 'temporal/duration.dart' as duration;
import 'temporal/instance.dart' as instance;
import 'temporal/range.calendar.dart' as range_calendar;
import 'temporal/range.dart' as range;

class _Temporal {
  const _Temporal();

  final Instance = instance.Instance.new;
  final Year = instance.Instance.year;
  final Month = instance.Instance.month;
  final Duration = duration.Duration.new;
  final Range = range.Range.new;
  final Calendar = calendar.Calendar.new;
  final RangeCalendar = range_calendar.RangeCalendar.new;
}

// the temporal inputs as ds.inputs.temporal.Instance(...), so Duration and Range do not collide with core and timex.
const temporal = _Temporal();
