import 'package:flutter_test/flutter_test.dart';
import 'package:retrovibed/design.kit/inputs/temporal/template.dart' as template;
import 'package:retrovibed/timex.dart' as timex;

void main() {
  group('Instant.hidden', () {
    final instant = template.Instant(timex.Layout('05.999'));

    test('hides the separator of a 999 fraction with nothing left', () {
      expect(instant.hidden(1, DateTime(2027, 1, 1, 0, 0, 5)), isTrue);
    });

    test('shows the separator while the fraction has digits', () {
      expect(instant.hidden(1, DateTime(2027, 1, 1, 0, 0, 5, 120)), isFalse);
    });

    test('shows everything else', () {
      expect(instant.hidden(0, DateTime(2027, 1, 1, 0, 0, 5)), isFalse);
    });
  });
}
