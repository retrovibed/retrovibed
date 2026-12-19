import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('SpanPart.width', () {
    test('the largest part is as wide as the total needs, at least 2', () {
      const hour = template.SpanPart(timex.Token(timex.Unit.hour, '15'), (null, null));
      expect(hour.width(const Duration(hours: 5)), 2);
      expect(hour.width(const Duration(hours: 26)), 2);
      expect(hour.width(const Duration(hours: 100)), 3);
      expect(hour.width(const Duration(hours: -100)), 3);
    });

    test('a part with a larger one is always 2', () {
      const minute = template.SpanPart(timex.Token(timex.Unit.minute, '04'), (3600000000, null));
      expect(minute.width(const Duration(hours: 500)), 2);
    });

    test('a fraction is 3', () {
      const fraction = template.SpanPart(timex.Token(timex.Unit.fraction, '000'), (1000000, null));
      expect(fraction.width(const Duration(hours: 500)), 3);
    });
  });
}
