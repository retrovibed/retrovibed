import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('iso8601', () {
    test('parses utc', () {
      expect(timex.iso8601('2027-03-20T08:00:00Z'), DateTime.utc(2027, 3, 20, 8));
    });

    test('converts an offset to utc', () {
      final ts = timex.iso8601('2027-03-20T08:00:00+02:00');
      expect(ts, DateTime.utc(2027, 3, 20, 6));
      expect(ts.isUtc, isTrue);
    });

    test('is neginf when empty', () {
      expect(timex.iso8601(''), timex.neginf);
    });

    test('is the given value when empty', () {
      expect(timex.iso8601('', empty: timex.epoch), timex.epoch);
    });

    test('is neginf when it cannot be parsed', () {
      expect(timex.iso8601('garbage'), timex.neginf);
    });

    test('is the given value when it cannot be parsed', () {
      expect(timex.iso8601('garbage', empty: timex.epoch), timex.epoch);
    });
  });
}
