import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('SpanPart.value', () {
    test('the largest part holds the whole total', () {
      const hour = template.SpanPart(timex.Token(timex.Unit.hour, '15'), (null, null));
      expect(hour.value(const Duration(hours: 100, minutes: 5)), 100);
    });

    test('a part holds what is left after the next larger part', () {
      const hour = template.SpanPart(timex.Token(timex.Unit.hour, '15'), (86400000000, null));
      const minute = template.SpanPart(timex.Token(timex.Unit.minute, '04'), (3600000000, null));
      expect(hour.value(const Duration(hours: 26)), 2);
      expect(minute.value(const Duration(hours: 1, minutes: 30)), 30);
    });

    test('a part skips the larger parts the layout does not have', () {
      const second = template.SpanPart(timex.Token(timex.Unit.second, '05'), (3600000000, null));
      expect(second.value(const Duration(hours: 1, minutes: 1, seconds: 5)), 65);
    });

    test('reads the size of a negative duration', () {
      const hour = template.SpanPart(timex.Token(timex.Unit.hour, '15'), (null, null));
      expect(hour.value(const Duration(hours: -3)), 3);
    });

    test('reads the milliseconds and the microseconds of a fraction', () {
      const fraction = template.SpanPart(timex.Token(timex.Unit.fraction, '000000'), (1000000, 1000));
      const d = Duration(seconds: 1, milliseconds: 123, microseconds: 456);
      expect(fraction.value(d), 123);
      expect(fraction.value(d, chunk: 1), 456);
    });

    test('is 0 for what is not a number', () {
      const sign = template.SpanPart(timex.Token(timex.Unit.sign, '±'), (null, null));
      expect(sign.value(const Duration(hours: 3)), 0);
    });
  });
}
