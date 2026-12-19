import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Token.set', () {
    final d = DateTime(2027, 1, 15, 8, 30, 45, 123, 456);

    test('sets one unit and keeps the rest', () async {
      expect(await const timex.Token(timex.Unit.month, '01').set(d, 3), DateTime(2027, 3, 15, 8, 30, 45, 123, 456));
      expect(await const timex.Token(timex.Unit.year, '2006').set(d, 2030), DateTime(2030, 1, 15, 8, 30, 45, 123, 456));
      expect(await const timex.Token(timex.Unit.minute, '04').set(d, 5), DateTime(2027, 1, 15, 8, 5, 45, 123, 456));
    });

    test('completes with a FormatException for a month that does not exist', () async {
      await expectLater(const timex.Token(timex.Unit.month, '01').set(d, 13), throwsFormatException);
    });

    test('completes with a FormatException for a day the month does not have', () async {
      await expectLater(
        const timex.Token(timex.Unit.day, '02').set(DateTime(2027, 2, 1), 30),
        throwsFormatException,
      );
    });

    test('completes with a FormatException for a leap day in a year without one', () async {
      await expectLater(
        const timex.Token(timex.Unit.year, '2006').set(DateTime(2028, 2, 29), 2027),
        throwsFormatException,
      );
    });

    test('completes with a FormatException for an hour that does not exist', () async {
      await expectLater(const timex.Token(timex.Unit.hour, '15').set(d, 25), throwsFormatException);
    });

    test('keeps pm when setting the 12 hour clock', () async {
      const hour = timex.Token(timex.Unit.hour, '03');
      expect((await hour.set(DateTime(2027, 1, 15, 13), 5)).hour, 17);
      expect((await hour.set(DateTime(2027, 1, 15, 9), 5)).hour, 5);
      expect((await hour.set(DateTime(2027, 1, 15, 13), 12)).hour, 12);
      expect((await hour.set(DateTime(2027, 1, 15, 9), 12)).hour, 0);
    });

    test('moves the hour between am and pm for the meridiem', () async {
      const meridiem = timex.Token(timex.Unit.meridiem, 'PM');
      expect((await meridiem.set(DateTime(2027, 1, 15, 9), 1)).hour, 21);
      expect((await meridiem.set(DateTime(2027, 1, 15, 21), 0)).hour, 9);
    });

    test('sets the milliseconds and the microseconds of a fraction', () async {
      const fraction = timex.Token(timex.Unit.fraction, '000000');
      expect((await fraction.set(d, 7)).millisecond, 7);
      expect((await fraction.set(d, 7)).microsecond, 456);
      expect((await fraction.set(d, 7, chunk: 1)).microsecond, 7);
      expect((await fraction.set(d, 7, chunk: 1)).millisecond, 123);
    });

    test('completes with a FormatException for what cannot be set', () async {
      await expectLater(const timex.Token(timex.Unit.monthName, 'January').set(d, 1), throwsFormatException);
      await expectLater(const timex.Token(timex.Unit.sign, '±').set(d, 1), throwsFormatException);
    });
  });
}
