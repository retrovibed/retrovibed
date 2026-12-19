import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('SpanPart.format', () {
    test('writes the sign', () {
      const sign = template.SpanPart(timex.Token(timex.Unit.sign, '±'), (null, null));
      expect(sign.format(const Duration(hours: 1)), '+');
      expect(sign.format(const Duration(hours: -1)), '-');
      expect(sign.format(Duration.zero), '+');
    });

    test('pads the 2 digit tokens', () {
      const hour = template.SpanPart(timex.Token(timex.Unit.hour, '15'), (null, null));
      expect(hour.format(const Duration(hours: 5)), '05');
    });

    test('does not pad the single digit tokens', () {
      const hour = template.SpanPart(timex.Token(timex.Unit.second, '5'), (null, null));
      expect(hour.format(const Duration(seconds: 5)), '5');
    });

    test('pads with a space for _2', () {
      const day = template.SpanPart(timex.Token(timex.Unit.day, '_2'), (null, null));
      expect(day.format(const Duration(days: 5)), ' 5');
    });

    test('writes the largest part as wide as it needs', () {
      const hour = template.SpanPart(timex.Token(timex.Unit.hour, '15'), (null, null));
      expect(hour.format(const Duration(hours: 100)), '100');
    });

    test('writes a fraction of a second', () {
      const fraction = template.SpanPart(timex.Token(timex.Unit.fraction, '000'), (1000000, null));
      expect(fraction.format(const Duration(seconds: 1, milliseconds: 120)), '120');
    });

    test('drops the trailing zeros of a 999 fraction', () {
      const fraction = template.SpanPart(timex.Token(timex.Unit.fraction, '999'), (1000000, null));
      expect(fraction.format(const Duration(seconds: 1, milliseconds: 120)), '12');
      expect(fraction.format(const Duration(seconds: 1)), '');
    });

    test('writes a separator as is', () {
      const separator = template.SpanPart(timex.Token(timex.Unit.separator, '.'), (null, null));
      expect(separator.format(const Duration(hours: 1)), '.');
    });
  });
}
