import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Span.hidden', () {
    final span = template.Span(timex.Layout('05.999'));

    test('hides the separator of a 999 fraction with nothing left', () {
      expect(span.hidden(1, const Duration(seconds: 5)), isTrue);
    });

    test('shows the separator while the fraction has digits', () {
      expect(span.hidden(1, const Duration(seconds: 5, milliseconds: 120)), isFalse);
    });

    test('shows everything else', () {
      expect(span.hidden(0, const Duration(seconds: 5)), isFalse);
      expect(span.hidden(2, const Duration(seconds: 5)), isFalse);
    });

    test('shows the separator of a 000 fraction', () {
      expect(template.Span(timex.Layout('05.000')).hidden(1, const Duration(seconds: 5)), isFalse);
    });
  });
}
