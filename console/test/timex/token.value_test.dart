import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Token.value', () {
    final d = DateTime(2027, 3, 4, 13, 6, 7, 123, 456);

    test('reads the number of each unit', () {
      expect(const timex.Token(timex.Unit.year, '2006').value(d), 2027);
      expect(const timex.Token(timex.Unit.month, '01').value(d), 3);
      expect(const timex.Token(timex.Unit.day, '02').value(d), 4);
      expect(const timex.Token(timex.Unit.minute, '04').value(d), 6);
      expect(const timex.Token(timex.Unit.second, '05').value(d), 7);
    });

    test('reads the 24 hour clock', () {
      expect(const timex.Token(timex.Unit.hour, '15').value(d), 13);
    });

    test('reads the 12 hour clock as 1 to 12', () {
      expect(const timex.Token(timex.Unit.hour, '03').value(d), 1);
      expect(const timex.Token(timex.Unit.hour, '03').value(DateTime(2027, 1, 1, 0)), 12);
      expect(const timex.Token(timex.Unit.hour, '03').value(DateTime(2027, 1, 1, 12)), 12);
    });

    test('reads the milliseconds and the microseconds of a fraction', () {
      const fraction = timex.Token(timex.Unit.fraction, '000000');
      expect(fraction.value(d), 123);
      expect(fraction.value(d, chunk: 1), 456);
    });

    test('reads the meridiem as 1 for pm', () {
      const meridiem = timex.Token(timex.Unit.meridiem, 'PM');
      expect(meridiem.value(d), 1);
      expect(meridiem.value(DateTime(2027, 1, 1, 9)), 0);
    });

    test('is 0 for what is not a number', () {
      expect(const timex.Token(timex.Unit.separator, '.').value(d), 0);
      expect(const timex.Token(timex.Unit.monthName, 'January').value(d), 0);
    });
  });
}
