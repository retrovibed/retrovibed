import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Span.editable', () {
    test('is true for days, hours, minutes, seconds, fractions and the sign', () {
      expect(template.Span(timex.Layout('±02d 15:04:05.000')).editable, isTrue);
      expect(template.Span(timex.Layout('15:04:05.000000')).editable, isTrue);
    });

    test('is false for years and months', () {
      expect(template.Span(timex.Layout('2006')).editable, isFalse);
      expect(template.Span(timex.Layout('01')).editable, isFalse);
    });

    test('is false for the 12 hour clock', () {
      expect(template.Span(timex.Layout('03:04')).editable, isFalse);
      expect(template.Span(timex.Layout('15:04 PM')).editable, isFalse);
    });

    test('is false for names', () {
      expect(template.Span(timex.Layout('Monday')).editable, isFalse);
    });

    test('is false for a fraction that is not whole milli or microseconds', () {
      expect(template.Span(timex.Layout('05.0000')).editable, isFalse);
    });
  });
}
