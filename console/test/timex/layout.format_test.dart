import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Layout.format', () {
    final d = DateTime(2027, 1, 15, 8, 30, 45, 123, 456);

    test('writes the datetime layout', () {
      expect(timex.Layout(timex.Layout.datetime).format(d), '2027/01/15 08:30:45');
    });

    test('writes a millisecond fraction', () {
      expect(timex.Layout(timex.Layout.datetimeMilli).format(d), '2027/01/15 08:30:45.123');
    });

    test('writes a microsecond fraction', () {
      expect(timex.Layout(timex.Layout.datetimeMicro).format(d), '2027/01/15 08:30:45.123456');
    });

    test('writes literal text as is', () {
      expect(timex.Layout('at 15h').format(d), 'at 08h');
    });

    test('writes the 24 hour clock', () {
      expect(timex.Layout('15:04').format(DateTime(2027, 1, 15, 13, 5)), '13:05');
    });

    test('writes the 12 hour clock with the meridiem', () {
      expect(timex.Layout('03:04 PM').format(DateTime(2027, 1, 15, 13, 5)), '01:05 PM');
    });

    test('writes midnight as 12 AM', () {
      expect(timex.Layout('03:04 PM').format(DateTime(2027, 1, 15, 0, 5)), '12:05 AM');
    });

    test('writes a lower case meridiem when the layout does', () {
      expect(timex.Layout('3pm').format(DateTime(2027, 1, 15, 13)), '1pm');
    });

    test('does not pad the single digit tokens', () {
      expect(timex.Layout('1/2 3:4:5').format(DateTime(2027, 3, 4, 5, 6, 7)), '3/4 5:6:7');
    });

    test('pads the day with a space for _2', () {
      expect(timex.Layout('_2').format(DateTime(2027, 1, 5)), ' 5');
    });

    test('writes the 2 digit year', () {
      expect(timex.Layout('06').format(d), '27');
    });

    test('writes month and weekday names', () {
      expect(timex.Layout('Mon Jan 02').format(d), 'Fri Jan 15');
      expect(timex.Layout('Monday January').format(d), 'Friday January');
    });

    test('keeps trailing zeros for a 000 fraction', () {
      expect(timex.Layout('05.000').format(DateTime(2027, 1, 1, 0, 0, 1, 120)), '01.120');
    });

    test('drops trailing zeros of a 999 fraction', () {
      expect(timex.Layout('05.999').format(DateTime(2027, 1, 1, 0, 0, 1, 120)), '01.12');
    });

    test('drops the separator of a 999 fraction with nothing left', () {
      expect(timex.Layout('05.999').format(DateTime(2027, 1, 1, 0, 0, 1)), '01');
    });

    test('writes the sign token as is', () {
      expect(timex.Layout('±15').format(d), '±08');
    });
  });
}
