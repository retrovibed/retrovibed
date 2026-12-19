export 'inputs/bytes.dart';
export 'inputs/mimetype.dart';
export 'inputs/date.dart';
export 'inputs/date.range.dart';
export 'inputs/duration.dart';
export 'inputs/rate.limit.dart';
export 'inputs/temporal.calendar.dart';
export 'inputs/temporal.duration.dart';
export 'inputs/temporal.instance.dart';
export 'inputs/temporal.month.dart';
export 'inputs/temporal.range.dart';
export 'inputs/temporal.time.dart';
export 'inputs/temporal.year.dart';
export 'inputs/time.range.dart';
export 'inputs/uint64.dart';

void _notimplemented(String s) {
  return print(s);
}

void defaulttap() => _notimplemented("tap not implemented");

Future<T> defaulttapfn<T>(T v) {
  _notimplemented("tap not implemented");
  return Future.value(v);
}

Future<void> defaulttapv({String msg = "tap not implemented"}) => Future.sync(() => _notimplemented(msg));
