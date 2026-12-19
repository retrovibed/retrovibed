import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Layout.parse', () {
    test('parses what format wrote', () {
      final d = DateTime(2027, 1, 15, 8, 30, 45, 123, 456);
      final layout = timex.Layout(timex.Layout.datetimeMicro);
      expect(layout.parse(layout.format(d)), d);
    });

    test('takes the parts the layout does not have from base', () {
      expect(
        timex.Layout('15:04').parse('08:30', base: DateTime(2027, 3, 4, 9, 9, 9)),
        DateTime(2027, 3, 4, 8, 30, 9),
      );
    });

    test('parses the 12 hour clock', () {
      final base = DateTime(2027, 1, 1);
      expect(timex.Layout('03:04 PM').parse('01:05 PM', base: base), DateTime(2027, 1, 1, 13, 5));
      expect(timex.Layout('03:04 PM').parse('12:05 AM', base: base), DateTime(2027, 1, 1, 0, 5));
      expect(timex.Layout('03:04 PM').parse('12:05 PM', base: base), DateTime(2027, 1, 1, 12, 5));
    });

    test('parses unpadded numbers', () {
      expect(timex.Layout('1/2').parse('3/4', base: DateTime(2027)), DateTime(2027, 3, 4));
      expect(timex.Layout('1/2').parse('12/25', base: DateTime(2027)), DateTime(2027, 12, 25));
    });

    test('pivots the 2 digit year like golang', () {
      final base = DateTime(2000, 1, 1);
      expect(timex.Layout('06').parse('69', base: base)?.year, 1969);
      expect(timex.Layout('06').parse('68', base: base)?.year, 2068);
    });

    test('parses a 999 fraction that is absent', () {
      final base = DateTime(2027, 1, 1);
      expect(timex.Layout('05.999').parse('07', base: base), DateTime(2027, 1, 1, 0, 0, 7));
      expect(timex.Layout('05.999').parse('07.5', base: base), DateTime(2027, 1, 1, 0, 0, 7, 500));
    });

    test('is null for a month that does not exist', () {
      expect(timex.Layout('2006/01/02').parse('2027/13/01'), isNull);
    });

    test('is null for a day that does not exist', () {
      expect(timex.Layout('2006/01/02').parse('2027/02/30'), isNull);
    });

    test('is null when the literal does not match', () {
      expect(timex.Layout('2006/01/02').parse('2027-01-15'), isNull);
    });

    test('is null with text left over', () {
      expect(timex.Layout('2006').parse('2027x'), isNull);
    });

    test('is null when the value is too short', () {
      expect(timex.Layout('2006/01/02').parse('2027/01'), isNull);
    });

    test('is null for names, they cannot be parsed', () {
      expect(timex.Layout('Jan').parse('Jan'), isNull);
      expect(timex.Layout('Monday').parse('Friday'), isNull);
    });

    test('is null for the sign, a time has none', () {
      expect(timex.Layout('±15').parse('+08'), isNull);
    });
  });
}
