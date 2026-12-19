import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('SpanPart.limit', () {
    test('the largest part is not capped by what it shows', () {
      const hour = template.SpanPart(timex.Token(timex.Unit.hour, '15'), (null, null));
      expect(hour.limit(const Duration(hours: 1)), greaterThan(hour.width(const Duration(hours: 1))));
      expect(hour.limit(const Duration(hours: 1)), greaterThanOrEqualTo(4));
    });

    test('a part with a larger one takes what it shows', () {
      const minute = template.SpanPart(timex.Token(timex.Unit.minute, '04'), (3600000000, null));
      expect(minute.limit(const Duration(hours: 1)), 2);
    });

    test('a fraction takes 3', () {
      const fraction = template.SpanPart(timex.Token(timex.Unit.fraction, '000'), (1000000, null));
      expect(fraction.limit(const Duration(hours: 1)), 3);
    });
  });
}
