import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('SpanPart.set', () {
    const minute = template.SpanPart(timex.Token(timex.Unit.minute, '04'), (3600000000, null));
    const hour = template.SpanPart(timex.Token(timex.Unit.hour, '15'), (null, null));

    test('sets the part and keeps the rest', () async {
      expect(
        await minute.set(const Duration(hours: 1, minutes: 30, seconds: 15), 45),
        const Duration(hours: 1, minutes: 45, seconds: 15),
      );
    });

    test('carries what the part cannot hold into the larger parts', () async {
      expect(await minute.set(const Duration(hours: 1, minutes: 30), 75), const Duration(hours: 2, minutes: 15));
    });

    test('lowers the part without borrowing', () async {
      expect(await minute.set(const Duration(hours: 1, minutes: 30), 0), const Duration(hours: 1));
    });

    test('the largest part is not capped', () async {
      expect(await hour.set(const Duration(hours: 1), 250), const Duration(hours: 250));
    });

    test('keeps the sign', () async {
      expect(await minute.set(const Duration(hours: -1, minutes: -30), 75), const Duration(hours: -2, minutes: -15));
    });

    test('sets the milliseconds and the microseconds of a fraction', () async {
      const fraction = template.SpanPart(timex.Token(timex.Unit.fraction, '000000'), (1000000, 1000));
      const d = Duration(seconds: 1, milliseconds: 123, microseconds: 456);
      expect(await fraction.set(d, 7), const Duration(seconds: 1, milliseconds: 7, microseconds: 456));
      expect(await fraction.set(d, 7, chunk: 1), const Duration(seconds: 1, milliseconds: 123, microseconds: 7));
    });

    test('completes with a FormatException for what is not a number', () async {
      const sign = template.SpanPart(timex.Token(timex.Unit.sign, '±'), (null, null));
      await expectLater(sign.set(const Duration(hours: 1), 1), throwsFormatException);
    });
  });
}
